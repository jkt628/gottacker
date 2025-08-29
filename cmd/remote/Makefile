all:
	@-sed -ne '/^\t/d;/^all:/d;s/:.*/ | /;H;$${g;s/^/Usage: make [/;s/ | $$/]/; s/\n//g;p;q}' $(firstword $(MAKEFILE_LIST)) >&2
remote: *.go
	go build -o $@ .
elecrow-rp2350: *.go
	tinygo build -o $@ -target $@ -ldflags="-X 'main.WiFiSSID=${WiFiSSID}'" -ldflags="-X 'main.WiFiPassword=${WiFiPassword}'" .
