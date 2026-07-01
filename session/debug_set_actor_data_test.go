package session

import "testing"

func TestFormatActorMetadataSummaryOrdersKeysAndTypes(t *testing.T) {
	summary := formatActorMetadataSummary(map[uint32]interface{}{
		37: "owner",
		2:  uint8(1),
		11: true,
	})

	want := "2:uint8=1, 11:bool=true, 37:string=\"owner\""
	if summary != want {
		t.Fatalf("unexpected summary: got %q want %q", summary, want)
	}
}

func TestFormatActorMetadataSummaryEmpty(t *testing.T) {
	if got := formatActorMetadataSummary(nil); got != "empty" {
		t.Fatalf("unexpected summary for empty metadata: %q", got)
	}
}
