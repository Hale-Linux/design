module github.com/Hale-Linux/design

go 1.27

replace (
	github.com/Hale-Linux/brand => ../brand
	github.com/Hale-Linux/terminal => ../terminal
	github.com/Hale-Linux/theme => ../theme
)

require (
	github.com/Hale-Linux/brand v0.0.0
	github.com/Hale-Linux/terminal v0.0.0
	github.com/Hale-Linux/theme v0.0.0
)

require (
	github.com/godbus/dbus/v5 v5.2.4 // indirect
	golang.org/x/image v0.47.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
)
