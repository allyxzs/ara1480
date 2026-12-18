.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1480-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1480 demo
grafico:
	./bin/ara1480 grafico assets/grafico.svg
serve:
	./bin/ara1480 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1480 grafico /tmp/ara1480-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1480-grafico-check.svg
	./bin/ara1480 demo > /dev/null
	./bin/ara1480 analyze exemplo/entries.json > /dev/null
clean:
	rm -f bin/.ara1480-bin
