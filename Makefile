.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1236-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1236 demo
grafico:
	./bin/ara1236 grafico assets/grafico.svg
serve:
	./bin/ara1236 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1236 grafico /tmp/ara1236-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1236-grafico-check.svg
	./bin/ara1236 demo > /dev/null
	./bin/ara1236 diagnose exemplo/ativos.json > /dev/null
clean:
	rm -f bin/.ara1236-bin
