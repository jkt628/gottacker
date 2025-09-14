remote.arm: export GOARCH=arm64
remote remote.arm: *.go
	go build -o $@ .

.PHONY: clean
clean:
	rm -f remote remote.arm
	go clean -cache
