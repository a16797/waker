SRC := $(shell find . -name '*.go' -not -name '*_test.go')

waker:		$(SRC)
	go build -o $@ ./cmd/waker

piwaker:	$(SRC)
	env GOOS=linux GOARCH=arm GOARM=5 go build -o $@ ./cmd/waker

.PHONY: vet
vet:
	go vet ./...

.PHONY: test
test:
	go test -race ./...

.PHONY: all
all:	waker piwaker

.PHONY: clean
clean:
	rm -f waker piwaker
