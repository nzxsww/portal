package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/paroxity/portal"
	"github.com/paroxity/portal/internal"
	portallog "github.com/paroxity/portal/log"
	portalprotocol "github.com/paroxity/portal/protocol"
	"github.com/paroxity/portal/server"
	"github.com/paroxity/portal/session"
	"github.com/paroxity/portal/socket"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/text"
	"github.com/sirupsen/logrus"
)

const configPath = "config.json"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	logger := logrus.New()
	logger.SetFormatter(&logrus.TextFormatter{
		ForceColors:     true,
		FullTimestamp:   true,
		TimestampFormat: "15:04:05",
	})

	conf, err := readConfig(configPath, logger)
	if err != nil {
		return err
	}

	if conf.Logger.File != "" {
		fileLogger, err := portallog.New(conf.Logger.File)
		if err != nil {
			return fmt.Errorf("create file logger: %w", err)
		}
		logger.SetOutput(fileLogger)
	}

	level, err := logrus.ParseLevel(conf.Logger.Level)
	if err != nil {
		logger.Errorf("unable to parse log level %q: %v", conf.Logger.Level, err)
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	resourcePacks, err := portal.LoadResourcePacks(conf.ResourcePacks.Directory)
	if err != nil {
		return fmt.Errorf("load resource packs: %w", err)
	}
	for i, pack := range resourcePacks {
		if key, ok := conf.ResourcePacks.EncryptionKeys[pack.UUID().String()]; ok {
			resourcePacks[i] = pack.WithContentKey(key)
		}
	}

	protocols := portalprotocol.DefaultCatalog()
	if os.Getenv("PORTAL_DEBUG_CONVERSION") == "1" {
		protocols = portalprotocol.DebugCatalog()
		logger.Infof("protocol conversion debug enabled via PORTAL_DEBUG_CONVERSION")
	}
	autoLogin := true
	p := portal.New(portal.Options{
		Logger:    logger,
		Address:   conf.Network.Address,
		AutoLogin: &autoLogin,
		Protocols: protocols,
		Whitelist: session.NewSimpleWhitelist(conf.Whitelist.Enabled, conf.Whitelist.Players),
		ListenConfig: minecraft.ListenConfig{
			StatusProvider:         portal.NewMOTDStatusProvider("Portal"),
			AuthenticationDisabled: conf.Network.DisableAuthentication,
			ResourcePacks:          resourcePacks,
			TexturePacksRequired:   conf.ResourcePacks.Required,
			AcceptedProtocols:      protocols.All(),
		},
	})

	if !conf.LoadBalancer.Enabled {
		p.SetLoadBalancer(session.NewDefaultLoadBalancer(p.ServerRegistry(), conf.LoadBalancer.Default))
		logger.Infof("load balancer disabled, using default server %q", conf.LoadBalancer.Default)
	}

	if err := registerServers(p, conf.Servers, logger); err != nil {
		return err
	}

	if err := validateBackendSelection(p, conf); err != nil {
		return err
	}

	if err := p.Listen(); err != nil {
		return fmt.Errorf("listen on %s: %w", conf.Network.Address, err)
	}
	logger.Infof("proxy listening on %s", conf.Network.Address)

	if err := startCommunicationServer(p, conf, logger); err != nil {
		return err
	}

	for {
		s, err := p.Accept()
		if err != nil {
			if s != nil {
				s.Disconnect(text.Colourf("<red>%v</red>", err))
			}
			logger.Errorf("accept failed: %v", err)
			continue
		}

		logger.Infof("accepted %s -> %s", s.Conn().IdentityData().DisplayName, s.Server().Name())
	}
}

func registerServers(p *portal.Portal, configs []portal.ServerConfig, logger internal.Logger) error {
	if len(configs) == 0 {
		return fmt.Errorf("no backend servers configured in %s", configPath)
	}

	for _, cfg := range configs {
		p.ServerRegistry().AddServer(server.New(
			cfg.Name,
			cfg.Address,
			portalprotocol.ID(cfg.ProtocolID),
			cfg.GameVersion,
			cfg.DiscoverProtocol,
		))
		logger.Infof("registered server %q at %s (protocol=%d version=%q discover=%t)",
			cfg.Name, cfg.Address, cfg.ProtocolID, cfg.GameVersion, cfg.DiscoverProtocol)
	}

	return nil
}

func validateBackendSelection(p *portal.Portal, conf portal.Config) error {
	if conf.LoadBalancer.Enabled || conf.LoadBalancer.Default == "" {
		return nil
	}

	for _, srv := range p.ServerRegistry().Servers() {
		if srv.Name() == conf.LoadBalancer.Default {
			return nil
		}
	}

	return fmt.Errorf("default backend %q not found among configured servers", conf.LoadBalancer.Default)
}

func startCommunicationServer(p *portal.Portal, conf portal.Config, logger internal.Logger) error {
	if strings.TrimSpace(conf.Network.Communication.Address) == "" || strings.TrimSpace(conf.Network.Communication.Secret) == "" {
		logger.Infof("socket communication disabled")
		return nil
	}

	socketServer := socket.NewDefaultServer(
		conf.Network.Communication.Address,
		conf.Network.Communication.Secret,
		p.SessionStore(),
		p.ServerRegistry(),
		logger,
		conf.Network.ReaderLimits,
	)
	if err := socketServer.Listen(); err != nil {
		return fmt.Errorf("start socket communication on %s: %w", conf.Network.Communication.Address, err)
	}

	logger.Infof("socket communication listening on %s", conf.Network.Communication.Address)
	if conf.PlayerLatency.Report {
		go socketServer.ReportPlayerLatency(time.Second * time.Duration(conf.PlayerLatency.UpdateInterval))
	}

	return nil
}

func readConfig(path string, logger internal.Logger) (portal.Config, error) {
	conf := portal.DefaultConfig()

	if _, err := os.Stat(path); os.IsNotExist(err) {
		data, err := json.MarshalIndent(conf, "", "\t")
		if err != nil {
			return conf, fmt.Errorf("encode default config: %w", err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return conf, fmt.Errorf("create default config %s: %w", path, err)
		}
		logger.Infof("created default config at %s", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return conf, fmt.Errorf("read config %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &conf); err != nil {
		return conf, fmt.Errorf("decode config %s: %w", path, err)
	}

	return conf, nil
}
