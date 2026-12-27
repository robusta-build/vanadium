package version

import "testing"

func TestCurrentIsDevWhenNothingIsLinked(t *testing.T) {
	if got := Current(); got != Dev || Dev != "0.0.0-dev" {
		t.Errorf("got %q", got)
	}
}

func TestCurrentNeverReturnsAnEmptyString(t *testing.T) {
	version = ""
	defer func() { version = Dev }()
	if got := Current(); got != Dev {
		t.Errorf("got %q", got)
	}
}

func TestCurrentGivesTheLinkedVersion(t *testing.T) {
	version = "0.1.0-rc.3"
	defer func() { version = Dev }()
	if got := Current(); got != "0.1.0-rc.3" {
		t.Errorf("got %q", got)
	}
}

func TestKeyIsVanadiumAndTheFormerKeyIsRbc(t *testing.T) {
	if Key != "vanadium" || FormerKey != "rbc" {
		t.Errorf("got %q, %q", Key, FormerKey)
	}
}
