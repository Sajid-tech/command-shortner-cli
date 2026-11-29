# Build the binary
build:
	@echo make build

clean: ## Remove build output
	@echo make clean

%.o: %.c
	cc -c $<

.PHONY: build clean
VERSION := 1.0
dist/app: build
	@echo dist
