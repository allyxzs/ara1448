.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1448-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1448 demo
grafico:
	./bin/ara1448 grafico assets/grafico.svg
serve:
	./bin/ara1448 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1448 grafico /tmp/ara1448-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1448-grafico-check.svg
	./bin/ara1448 demo > /dev/null
	./bin/ara1448 atlas exemplo/craters.json > /dev/null
clean:
	rm -f bin/.ara1448-bin
