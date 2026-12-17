GO ?= go

.PHONY: docs

docs:
	test -s README.md
	test -s docs/README.md
	test -s docs/reference.md
	test -s CHANGELOG.md
	test -s LICENSE
	$(GO) test ./... -run '^Example' -count=1
