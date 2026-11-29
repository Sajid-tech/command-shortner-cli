package gistsync

import (
	"testing"
	"time"

	"github.com/Sajid-tech/command-shortner-cli/config"
	"github.com/Sajid-tech/command-shortner-cli/domain"
)

func TestDecide(t *testing.T) {
	sync := time.Now().Add(-time.Hour)
	before, after := sync.Add(-time.Minute), sync.Add(time.Minute)
	cases := []struct {
		s    Situation
		want Action
	}{
		{Situation{LocalModified: before, RemoteModified: before, LastSync: sync}, ActionNone},
		{Situation{LocalModified: after, RemoteModified: before, LastSync: sync}, ActionPush},
		{Situation{LocalModified: before, RemoteModified: after, LastSync: sync}, ActionPull},
		{Situation{LocalModified: after, RemoteModified: after, LastSync: sync}, ActionConflict},
		{Situation{RemoteEmpty: true, LastSync: sync}, ActionPush},
		{Situation{LocalModified: after, RemoteModified: after, ForcePull: true}, ActionPull},
		{Situation{ForcePush: true, ForcePull: true}, ActionPush},
	}
	for i, c := range cases {
		if got := Decide(c.s); got != c.want {
			t.Errorf("case %d: %s want %s", i, got, c.want)
		}
	}
}

func TestPayloadRoundTrip(t *testing.T) {
	f := &config.File{Aliases: map[string]*domain.Alias{"gs": domain.NewAlias("git status")}, Hosts: map[string]domain.StringList{"web": {"a@b"}}}
	text, err := PayloadFrom(f).Encode()
	if err != nil {
		t.Fatal(err)
	}
	p, err := DecodePayload(text)
	if err != nil || p.Aliases["gs"].Run.Default != "git status" || p.Hosts["web"][0] != "a@b" {
		t.Fatal(p, err)
	}
	target := &config.File{Settings: domain.Settings{Shell: "zsh"}}
	p.ApplyTo(target)
	if target.Aliases["gs"] == nil || target.Settings.Shell != "zsh" {
		t.Fatal("apply keeps settings")
	}
	empty, _ := DecodePayload("")
	if empty.Aliases == nil {
		t.Fatal("empty payload")
	}
}
