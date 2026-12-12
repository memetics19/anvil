// Package ops is anvil reboot and anvil upgrade: the deliberate, on-demand reboot and OS
// upgrade of a VM. The lab never reboots on its own and leaves routine patching to
// unattended-upgrades, so these are the operator's way to do it by hand: upgrade installs the
// new packages and a new kernel, reboot picks the kernel up. Both change state and ask first.
package ops

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/memetics19/anvil/cli/internal/app"
	"github.com/memetics19/anvil/cli/internal/repo"
	"github.com/memetics19/anvil/cli/internal/run"
)

func init() {
	app.Register(app.Command{Name: "reboot", Summary: "reboot a VM and wait for it to come back (make reboot)", Usage: rebootUsage, Run: cmdReboot, Order: 48})
	app.Register(app.Command{Name: "upgrade", Summary: "apt full-upgrade a VM, kernels and all (make upgrade)", Usage: upgradeUsage, Run: cmdUpgrade, Order: 49})
}

const rebootUsage = `usage: anvil reboot <vm> [--yes] [--dry-run]

Reboots the VM and waits for it to come back. Nothing in the lab reboots on its own, so this is
the deliberate way, for example to pick up a new kernel after anvil upgrade. The enclave and the
Proxmox hosts are never reboot targets here.

  --yes      do not ask first
  --dry-run  print the make command and run nothing

Example: anvil reboot ragnarok
`

const upgradeUsage = `usage: anvil upgrade <vm> [--yes] [--dry-run]

Updates the package lists and does an apt full-upgrade on the VM, kernels and all. It does not
reboot: run anvil reboot afterwards to pick up a new kernel. It simulates first (apt dry run)
and prints what would change, then after you confirm the real upgrade runs.

  --yes      do not ask after the simulation
  --dry-run  print the make commands and run nothing

Example: anvil upgrade ragnarok && anvil reboot ragnarok
`

// A VM name is letters, digits and the usual separators. It becomes ansible's --limit, so it
// must never carry anything a shell or a pattern would act on.
var hostRE = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]*$`)

func cmdReboot(a *app.App, args []string) int {
	host, yes, dry, code, ok := oneHost(a, "reboot", rebootUsage, args)
	if !ok {
		return code
	}
	r, ok := repo.Runner(a, dry)
	if !ok {
		return 1
	}
	if !dry && !yes && !app.AskYesNo(a.Stdin, a.Stdout, fmt.Sprintf("Reboot %s now and wait for it to return?", host)) {
		fmt.Fprintln(a.Stdout, "Nothing changed.")
		return 1
	}
	return r.Make(run.NewMake("reboot", "HOST", host), nil)
}

func cmdUpgrade(a *app.App, args []string) int {
	host, yes, dry, code, ok := oneHost(a, "upgrade", upgradeUsage, args)
	if !ok {
		return code
	}
	r, ok := repo.Runner(a, dry)
	if !ok {
		return 1
	}
	if code := r.Make(run.NewMake("upgrade", "HOST", host, "CHECK", "1"), nil); code != 0 {
		return code
	}
	if !dry && !yes && !app.AskYesNo(a.Stdin, a.Stdout, fmt.Sprintf("Upgrade %s now, kernels and all?", host)) {
		fmt.Fprintln(a.Stdout, "Nothing changed.")
		return 1
	}
	return r.Make(run.NewMake("upgrade", "HOST", host), nil)
}

// oneHost parses the shared "<vm> [--yes] [--dry-run]" form. ok is false when there is nothing
// to run (a help request, or a usage error whose code is returned).
func oneHost(a *app.App, name, usage string, args []string) (host string, yes, dry bool, code int, ok bool) {
	var pos []string
	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			fmt.Fprint(a.Stdout, usage)
			return "", false, false, 0, false
		case "--yes", "-y":
			yes = true
		case "--dry-run", "-n":
			dry = true
		default:
			if strings.HasPrefix(arg, "-") {
				fmt.Fprintf(a.Stderr, "anvil: %s: unknown option %q\n", name, arg)
				return "", false, false, 2, false
			}
			pos = append(pos, arg)
		}
	}
	if len(pos) != 1 {
		fmt.Fprint(a.Stderr, usage)
		return "", false, false, 2, false
	}
	if !hostRE.MatchString(pos[0]) {
		fmt.Fprintf(a.Stderr, "anvil: %s: not a VM name: %q\n", name, pos[0])
		return "", false, false, 2, false
	}
	return pos[0], yes, dry, 0, true
}
