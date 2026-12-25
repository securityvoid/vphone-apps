package main

import (
	"strings"
	"testing"
)

const builtOn = "Built on ipatool, unfairplay and vphone-cli — see --licenses\n"

func TestUsageUnknownCommand(t *testing.T) {
	for _, c := range []struct {
		args []string
		msg  string
	}{
		{[]string{"bogus"}, `unknown command "bogus"`},
		{[]string{"bo\x1bgus"}, `unknown command "bo?gus"`},
		{nil, "missing command"},
	} {
		e := newEnv(t, happy)
		wantExit(t, e.run(c.args...), 2, e)
		wantErr(t, e, "error: usage: "+c.msg+"\n"+usageText)
		if e.out.Len() != 0 || e.as.callList() != "" {
			t.Fatal(e.out, e.as.callList())
		}
	}
}

// Only the top-level block ends with the Built on line.
func TestUsageBuiltOnTopLevelOnly(t *testing.T) {
	e := newEnv(t, happy)
	wantExit(t, e.run("--help"), 0, e)
	if e.out.String() != usageText || !strings.HasSuffix(usageText, "\n\n"+builtOn) || e.errb.Len() != 0 {
		t.Fatalf("%q", e.out)
	}
	for _, b := range []string{searchBlock, installBlock, loginUsage, setupUsage, doctorBlock} {
		if strings.Contains(b, "Built on") {
			t.Fatalf("per-command block has Built on: %q", b)
		}
	}
}

// Bad flag and flag-without-value: exact message, the command's block, exit 2.
func TestUsageFlagErrorsSetupLoginDoctor(t *testing.T) {
	for _, c := range []struct {
		args  []string
		msg   string
		block string
	}{
		{[]string{"setup", "--bogus"}, "flag provided but not defined: -bogus", setupUsage},
		{[]string{"setup", "--interface"}, "flag needs an argument: -interface", setupUsage},
		{[]string{"login", "--bogus"}, "flag provided but not defined: -bogus", loginUsage},
		{[]string{"doctor", "--bogus"}, "flag provided but not defined: -bogus", doctorBlock},
		{[]string{"doctor", "--vm"}, "flag needs an argument: -vm", doctorBlock},
		{[]string{"doctor", "--socket"}, "flag needs an argument: -socket", doctorBlock},
		{[]string{"doctor", "--vm", "v1", "--socket", "/tmp/vphone.sock"}, "--vm and --socket cannot be used together", doctorBlock},
	} {
		e := newEnv(t, happy)
		wantExit(t, e.run(c.args...), 2, e)
		wantErr(t, e, "error: usage: "+c.msg+"\n"+c.block)
		if e.out.Len() != 0 || e.as.callList() != "" || len(e.steps) != 0 {
			t.Errorf("%v: something started", c.args)
		}
	}
}

func TestUsageHelp(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"-h"}, {"search", "--help"}, {"install", "-h"}, {"login", "--help"}} {
		e := newEnv(t, happy)
		wantExit(t, e.run(args...), 0, e)
		if !strings.Contains(e.out.String(), "usage:") || e.errb.Len() != 0 {
			t.Fatalf("%v: out=%q err=%q", args, e.out, e.errb)
		}
	}
}

// Every usage-error row of the design: exit 2, exact stderr bytes, nothing
// started.
func TestUsageInstallErrors(t *testing.T) {
	for _, c := range []struct {
		args  []string
		msg   string
		block string
	}{
		{[]string{"install", "--vm", "v1"}, "missing bundle id", installBlock},
		{[]string{"install", "--socket", "/tmp/vphone.sock"}, "missing bundle id", installBlock},
		{[]string{"install", "a", "b", "--vm", "v1"}, "expected one bundle id", installBlock},
		{[]string{"install", "foo"}, "--vm or --socket is required", installBlock},
		{[]string{"install", "foo", "--vm", "v1", "--socket", "/tmp/vphone.sock"}, "--vm and --socket cannot be used together", installBlock},
		{[]string{"install", "  ", "--vm", "v1"}, "missing bundle id", installBlock},
		{[]string{"install", "", "--vm", "v1"}, "missing bundle id", installBlock},
		{[]string{"install", "--id", "x", "--vm", "v"}, "flag provided but not defined: -id", installBlock},
		{[]string{"install", "--bogus", "foo", "--vm", "v"}, "flag provided but not defined: -bogus", installBlock},
		{[]string{"install", "foo", "--vm"}, "flag needs an argument: -vm", installBlock},
		{[]string{"install", "foo", "--socket"}, "flag needs an argument: -socket", installBlock},
		// precedence: the table order of the design decides which message wins
		{[]string{"install"}, "missing bundle id", installBlock},                // before --vm or --socket is required
		{[]string{"install", "a", "b"}, "expected one bundle id", installBlock}, // before --vm or --socket is required
		{[]string{"install", "--bogus"}, "flag provided but not defined: -bogus", installBlock},
		{[]string{"search", "--bogus"}, "flag provided but not defined: -bogus", searchBlock}, // before missing term
		{[]string{"search", "--vm", "v"}, "flag provided but not defined: -vm", searchBlock},
		{[]string{"search"}, "missing search term", searchBlock},
		{[]string{"search", "   "}, "missing search term", searchBlock},
		{[]string{"search", "--bogus", "x"}, "flag provided but not defined: -bogus", searchBlock},
		{[]string{"login", "extra"}, "unexpected argument extra", loginUsage},
	} {
		e := newEnv(t, happy)
		wantExit(t, e.run(c.args...), 2, e)
		wantErr(t, e, "error: usage: "+c.msg+"\n"+c.block)
		if e.as.callList() != "" || len(e.steps) != 0 || len(e.cacheEntries(t)) != 0 {
			t.Errorf("%v: something started: %q %v", c.args, e.as.callList(), e.steps)
		}
	}
}

func TestRepeatedVMFlagLastWins(t *testing.T) {
	e := newEnv(t, happy)
	wantExit(t, e.run("install", "com.example.app", "--vm", "v0", "--vm", "v1"), 0, e)
	if !strings.Contains(e.errb.String(), "Installing: Foo") {
		t.Fatal(e.out)
	}
	e = newEnv(t, happy)
	wantExit(t, e.run("install", "com.example.app", "--socket", "/no/such/sock", "--socket", e.srv.sockPath()), 0, e)
	if !strings.Contains(e.errb.String(), "Installing: Foo") {
		t.Fatal(e.out)
	}
}

const searchBlock = `usage: vphone-apps search <term...>
Prints NAME, ID (the bundle id for install), VERSION and PRICE.
Exit codes: 0 success, 1 failure, 2 usage error.
`

const installBlock = `usage: vphone-apps install <bundleId> (--vm <name> | --socket <path>) [flags]

flags:
  --vm <name>          target VM under ~/.vphone/machines
  --socket <path>      absolute path to a running VM's vphone.sock (mutually exclusive with --vm)
  --purchase           acquire a license first if the app is not owned
  --keep-account-data  keep Apple account data in the decrypted IPA
  --keep               keep the decrypted IPA if decrypt succeeds, even when a later step fails, and print its path
  --launch             launch the app after installing
Exit codes: 0 success, 1 failure, 2 usage error.
`

func TestUsageBlocks(t *testing.T) {
	for cmd, block := range map[string]string{"search": searchBlock, "install": installBlock} {
		e := newEnv(t, happy)
		wantExit(t, e.run(cmd, "--help"), 0, e)
		if e.out.String() != block || e.errb.Len() != 0 {
			t.Errorf("%s --help: out=%q err=%q", cmd, e.out, e.errb)
		}
		if e.as.callList() != "" || len(e.steps) != 0 || len(e.cacheEntries(t)) != 0 {
			t.Errorf("%s --help touched store/VM/cache: %q %v", cmd, e.as.callList(), e.steps)
		}
	}
	e := newEnv(t, happy)
	wantExit(t, e.run("install", "--vm", "v1"), 2, e)
	wantErr(t, e, "error: usage: missing bundle id\n"+installBlock)
	e = newEnv(t, happy)
	wantExit(t, e.run("install", "foo"), 2, e)
	wantErr(t, e, "error: usage: --vm or --socket is required\n"+installBlock)
	e = newEnv(t, happy)
	wantExit(t, e.run("search"), 2, e)
	wantErr(t, e, "error: usage: missing search term\n"+searchBlock)
}
