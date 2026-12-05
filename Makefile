.DEFAULT_GOAL := test

.PHONY: test
test: ## go vet and go test
	go vet ./...
	go test ./...

.PHONY: cover
cover: ## Fail when statement coverage of the module is under 95%
	go test -coverprofile=cover.out ./...
	@go tool cover -func=cover.out | awk '/^total:/ { sub("%","",$$3); print "coverage " $$3 "%"; if ($$3+0 < 95) { print "below 95%"; exit 1 } }'
	@rm -f cover.out
