package models

// KoboLink identifies the user behind the public Kobo page. Version changes when the user
// regenerates the link, which invalidates the codes of the previous versions.
type KoboLink struct {
	UserId  int
	Version int
}
