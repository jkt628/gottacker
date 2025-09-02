TARGETS := $(shell tinygo targets)
remote: *.go
	go build -o $@ .
${TARGETS}: main.go
	tinygo build -o $@.bin -target $@ -ldflags="-X 'main.WiFiSSID=${WiFiSSID}'" -ldflags="-X 'main.WiFiPassword=${WiFiPassword}'" .
