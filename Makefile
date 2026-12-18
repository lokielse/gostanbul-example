# Coverage for the whole module, from unit tests and an integration run,
# merged into one gostanbul report.

COVER := .cover
REPORT := coverage

.PHONY: test unit integration coverage open clean

test:
	go test ./...

## unit: unit tests; -coverpkg=./... also counts packages that have no tests
unit:
	mkdir -p $(COVER)
	go test -coverpkg=./... -coverprofile=$(COVER)/unit.out ./...

## integration: run the instrumented server and write $(COVER)/integration
integration:
	scripts/integration.sh $(COVER)/integration

## coverage: merge both into one report, skipping generated code
coverage: unit integration
	go tool gostanbul \
		-profile $(COVER)/unit.out \
		-coverdir $(COVER)/integration \
		-exclude '*_string.go' \
		-title gostanbul-example \
		-o $(REPORT)
	go tool gostanbul \
		-profile $(COVER)/unit.out \
		-exclude '*_string.go' \
		-title 'gostanbul-example (unit tests only)' \
		-o $(REPORT)/unit-only

open: coverage
	open $(REPORT)/index.html

clean:
	rm -rf $(COVER) $(REPORT) bin
