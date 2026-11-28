package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestAddManagedHeader(t *testing.T) {
	// Header goes on top for a normal file...
	got := string(addManagedHeader([]byte("body\n")))
	if !strings.HasPrefix(got, managedHeader) {
		t.Errorf("header not at top: %q", got)
	}
	// ...but below a shebang.
	got = string(addManagedHeader([]byte("#!/bin/sh\nbody\n")))
	want := "#!/bin/sh\n" + managedHeader + "body\n"
	if got != want {
		t.Errorf("shebang handling: got %q want %q", got, want)
	}
	if !reflect.DeepEqual(got[:len("#!/bin/sh")], "#!/bin/sh") {
		t.Errorf("shebang must stay first line")
	}
}

func TestBashrcGivesCtrlRToAtuin(t *testing.T) {
	// `fzf --bash` binds Ctrl-R to fzf's history widget, so the bash template
	// must rebind it to Atuin *after* fzf was initialized.
	body, err := templatesFS.ReadFile(shellenvBashrcSource)
	if err != nil {
		t.Fatal(err)
	}
	fzfInit := strings.Index(string(body), "fzf --bash")
	if fzfInit < 0 {
		t.Fatal("no `fzf --bash` initialization in templates/shellenv/bashrc")
	}
	atuinBind := strings.Index(string(body), `atuin-bind -m emacs '\C-r' atuin-search-emacs`)
	if atuinBind < 0 {
		t.Fatal("templates/shellenv/bashrc does not bind Ctrl-R to Atuin")
	}
	if atuinBind < fzfInit {
		t.Error("Ctrl-R is bound to Atuin before `fzf --bash` runs, so fzf wins")
	}
}
