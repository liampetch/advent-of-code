YEAR ?= 2026
DAY  ?= $(shell TZ=America/New_York date +%-d)
DIR   = $(YEAR)/day$(shell printf '%02d' $(DAY))

.PHONY: new run

new:
	go run ./cmd/new $(YEAR) $(DAY)

run:
	go run ./$(DIR)
