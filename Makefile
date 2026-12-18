.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1792-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1792 demo
grafico:
	./bin/ara1792 grafico assets/grafico.svg
serve:
	./bin/ara1792 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1792 grafico /tmp/ara1792-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1792-grafico-check.svg
	./bin/ara1792 demo > /dev/null
	./bin/ara1792 notebook exemplo/exemplo.json > /dev/null
clean:
	rm -f bin/.ara1792-bin
