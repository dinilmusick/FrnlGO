package frnlgo

import "strings"

type AccessibilityContract struct {
	Role      string
	Label     string
	Focusable bool
	Live      string
}

func (a AccessibilityContract) Valid() bool {
	return strings.TrimSpace(a.Role) != "" && strings.TrimSpace(a.Label) != "" &&
		(a.Live == "" || a.Live == "off" || a.Live == "polite" || a.Live == "assertive")
}

type FrontendFacade struct {
	components map[string]string
	routes     map[string]string
	themes     map[string]map[string]string
	active     string
	mounted    []string
}

func NewFrontendFacade() *FrontendFacade {
	return &FrontendFacade{
		components: map[string]string{},
		routes:     map[string]string{},
		themes: map[string]map[string]string{
			"light": {"bg": "#ffffff", "fg": "#111111"},
			"dark":  {"bg": "#111111", "fg": "#ffffff"},
		},
		active: "light",
	}
}

func (f *FrontendFacade) RegisterComponent(name, version string) { f.components[name] = version }
func (f *FrontendFacade) HasComponent(name string) bool          { _, ok := f.components[name]; return ok }
func (f *FrontendFacade) RegisterRoute(path, target string)      { f.routes[strings.Trim(path, "/")] = target }
func (f *FrontendFacade) Navigate(path string) (string, bool) {
	t, ok := f.routes[strings.Trim(path, "/")]
	return t, ok
}
func (f *FrontendFacade) SetTheme(name string) bool {
	if _, ok := f.themes[name]; !ok {
		return false
	}
	f.active = name
	return true
}
func (f *FrontendFacade) Token(key string) string { return f.themes[f.active][key] }
func (f *FrontendFacade) Mount(name string)       { f.mounted = append(f.mounted, name) }
func (f *FrontendFacade) Mounted() []string       { return f.mounted }
