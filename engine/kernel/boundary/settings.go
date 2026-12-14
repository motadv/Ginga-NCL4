package boundary

// ApplicationGroup prefixes the settings node's application group, which lives until the application is finished (A.3.5 p.112).
const ApplicationGroup = "application."

// SettingDefaults are the values the settings node holds when the document writes none (A.3.5 p.114, A.3.13 p.140).
var SettingDefaults = map[string]string{
	"default.focusBorderColor":        "blue",
	"default.focusBorderWidth":        "3",
	"default.focusBorderTransparency": "0",
	"default.selBorderColor":          "green",
}

// SettingAttributed asks Presentation control to set Variable on the settings node at Path, whose attribution Links hear.
type SettingAttributed struct{ Path, Variable, Value string }

// SettingsSnapshot asks for every script to be sent the settings values, which changed (D.5.4).
type SettingsSnapshot struct{ Values map[string]string }

func (SettingAttributed) kernelRequest() {}
func (SettingsSnapshot) kernelRequest()  {}

func (SettingAttributed) Name() string { return "setting-attributed" }
func (SettingsSnapshot) Name() string  { return "settings-snapshot" }
