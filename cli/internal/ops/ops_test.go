package ops

import (
	"strings"
	"testing"

	"github.com/memetics19/anvil/cli/internal/testlab"
)

func TestRebootAsksThenReboots(t *testing.T) {
	l := testlab.New(t)
	if code := l.Run("y\n", "reboot", "ragnarok"); code != 0 {
		t.Fatalf("exit %d: %s", code, l.Err.String())
	}
	if calls := l.MakeCalls(); len(calls) != 1 || calls[0] != "reboot HOST=ragnarok" {
		t.Fatalf("make calls = %q", calls)
	}
	if !strings.Contains(l.Out.String(), "Reboot ragnarok now") {
		t.Errorf("no confirmation prompt: %s", l.Out.String())
	}
}

func TestRebootNoRunsNothing(t *testing.T) {
	l := testlab.New(t)
	if code := l.Run("n\n", "reboot", "ragnarok"); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if calls := l.MakeCalls(); len(calls) != 0 {
		t.Fatalf("reboot ran on no: %q", calls)
	}
}

func TestUpgradeSimulatesThenUpgrades(t *testing.T) {
	l := testlab.New(t)
	if code := l.Run("y\n", "upgrade", "ragnarok"); code != 0 {
		t.Fatalf("exit %d: %s", code, l.Err.String())
	}
	calls := l.MakeCalls()
	if len(calls) != 2 || calls[0] != "upgrade HOST=ragnarok CHECK=1" || calls[1] != "upgrade HOST=ragnarok" {
		t.Fatalf("make calls = %q", calls)
	}
}

func TestUpgradeNoStopsAfterSimulation(t *testing.T) {
	l := testlab.New(t)
	if code := l.Run("n\n", "upgrade", "ragnarok"); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if calls := l.MakeCalls(); len(calls) != 1 || calls[0] != "upgrade HOST=ragnarok CHECK=1" {
		t.Fatalf("make calls = %q", calls)
	}
}

func TestRefusesBadOrMissingHost(t *testing.T) {
	l := testlab.New(t)
	for _, args := range [][]string{
		{"reboot"}, {"reboot", "a", "b"}, {"reboot", "../x"}, {"reboot", "rm -rf"},
		{"upgrade"}, {"upgrade", "a;b"}, {"upgrade", "--what"},
	} {
		if code := l.Run("", args...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
	if calls := l.MakeCalls(); len(calls) != 0 {
		t.Errorf("make ran for a bad host: %q", calls)
	}
}
