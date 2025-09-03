TARGETS := $(shell tinygo targets)
remote.arm: export GOARCH=arm64
remote remote.arm: *.go
	go build -o $@ .
${TARGETS}: main.go
	tinygo build -o $@.bin -target $@ -ldflags="-X 'main.WiFiSSID=${WiFiSSID}'" -ldflags="-X 'main.WiFiPassword=${WiFiPassword}'" .

.PHONY: clean
clean:
	rm -f *.bin remote remote.arm
