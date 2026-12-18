.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara2028-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara2028 demo
grafico:
	./bin/ara2028 grafico assets/grafico.svg
serve:
	./bin/ara2028 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara2028 grafico /tmp/ara2028-grafico-check.svg
	diff assets/grafico.svg /tmp/ara2028-grafico-check.svg
	./bin/ara2028 demo > /dev/null
	./bin/ara2028 tune exemplo/intersections.json > /dev/null
clean:
	rm -f bin/.ara2028-bin
