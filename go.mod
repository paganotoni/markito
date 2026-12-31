module markito

go 1.27

require (
	github.com/eduardolat/gomponents-lucide v1.4.0
	github.com/gomarkdown/markdown v0.0.0-20231222211730-1d6d20845b47
	github.com/lithammer/shortuuid/v4 v4.0.0
	github.com/mattn/go-sqlite3 v1.14.55
	go.leapkit.dev/core v0.5.5
	maragu.dev/gomponents v1.1.0
	maragu.dev/gomponents-htmx v0.6.1
)

require (
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/lib/pq v1.12.3 // indirect
	github.com/spf13/pflag v1.0.6 // indirect
	go.antoniopagano.com/tailo v0.0.11 // indirect
	go.leapkit.dev/tools v0.2.5 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

tool (
	go.antoniopagano.com/tailo
	go.leapkit.dev/tools/db
	go.leapkit.dev/tools/dev
)
