package nclua_test

import (
	"sync/atomic"
	"testing"
)

func seenBy(t *testing.T, settings map[string]string, script string) (*harness, any) {
	t.Helper()
	h := startWithSettings(t, func() map[string]string { return settings }, "main.lua", map[string]string{"main.lua": script})
	h.p.Start("", nil)
	got := posts(h.settled())
	if len(got) != 1 {
		t.Fatalf("posts = %v, want one", got)
	}
	return h, got[0]["seen"]
}

func TestSettingsReadsAVariableByGroupAndName(t *testing.T) {
	_, seen := seenBy(t, map[string]string{"default.focusBorderColor": "blue", "user.age": "42"}, `
		event.register(function()
			event.post('out', {class='user', seen=settings.default.focusBorderColor..'/'..settings.user.age})
		end)
	`)
	if seen != "blue/42" {
		t.Fatalf("seen = %v, want blue/42", seen)
	}
}

func TestSettingsReadsAnEmptyVariableAsAnEmptyString(t *testing.T) {
	_, seen := seenBy(t, map[string]string{"user.name": ""}, `
		event.register(function()
			event.post('out', {class='user', seen='['..settings.user.name..']'})
		end)
	`)
	if seen != "[]" {
		t.Fatalf("seen = %v, want []", seen)
	}
}

func TestSettingsReadsAnIndexedVariableWithBrackets(t *testing.T) {
	_, seen := seenBy(t, map[string]string{"system.screenSize(1)": "1920,1080"}, `
		event.register(function()
			event.post('out', {class='user', seen=settings.system.screenSize[1]})
		end)
	`)
	if seen != "1920,1080" {
		t.Fatalf("seen = %v, want 1920,1080", seen)
	}
}

func TestSettingsReadsNilForAnUndeclaredVariable(t *testing.T) {
	_, seen := seenBy(t, map[string]string{"user.age": "42"}, `
		event.register(function()
			event.post('out', {class='user', seen=tostring(settings.user.name)..'/'..tostring(settings.other)})
		end)
	`)
	if seen != "nil/nil" {
		t.Fatalf("seen = %v, want nil/nil", seen)
	}
}

func TestSettingsReadsTheLatestSnapshot(t *testing.T) {
	var snapshot atomic.Pointer[map[string]string]
	snapshot.Store(&map[string]string{"user.age": "42"})
	h := startWithSettings(t, func() map[string]string { return *snapshot.Load() }, "main.lua", map[string]string{"main.lua": `
		local user = settings.user
		event.register(function()
			event.post('out', {class='user', seen=user.age})
		end)
	`})
	h.p.Start("", nil)
	h.settled()
	snapshot.Store(&map[string]string{"user.age": "43"})
	h.p.Start("", nil)
	got := posts(h.settled())
	if len(got) != 2 || got[0]["seen"] != "42" || got[1]["seen"] != "43" {
		t.Fatalf("posts = %v, want 42 then 43", got)
	}
}

func TestAWriteToSettingsRaisesAnError(t *testing.T) {
	h, seen := seenBy(t, map[string]string{"default.focusBorderColor": "blue"}, `
		event.register(function()
			local ok = pcall(function() settings.default.focusBorderColor = 'red' end)
			local okGroup = pcall(function() settings.default = {} end)
			event.post('out', {class='user', seen=tostring(ok)..'/'..tostring(okGroup)..'/'..settings.default.focusBorderColor})
		end)
	`)
	if seen != "false/false/blue" {
		t.Fatalf("seen = %v, want false/false/blue", seen)
	}
	if errs := errorsOf(h.settled()); len(errs) != 0 {
		t.Fatalf("errors = %v, want none: only a system write aborts (D.6 p.416)", errs)
	}
}

func TestAWriteToASystemVariableAbortsTheObjectEvenWhenCaught(t *testing.T) {
	h := startWithSettings(t, func() map[string]string { return map[string]string{"system.zipCode": "24210"} }, "main.lua", map[string]string{"main.lua": `
		event.register(function()
			pcall(function() settings.system.zipCode = '0000000' end)
			event.post('out', {class='user', seen='after'})
		end)
	`})
	h.p.Start("", nil)
	outs := h.settled()
	if errs := errorsOf(outs); len(errs) != 1 {
		t.Fatalf("errors = %v, want the one that aborts the object (D.6 p.416)", errs)
	}
	if got := posts(outs); len(got) != 0 {
		t.Fatalf("posts = %v, want none once the object aborts", got)
	}
}
