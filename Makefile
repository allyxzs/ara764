.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara764-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara764 demo

grafico:
	./bin/ara764 grafico assets/grafico.svg

serve:
	./bin/ara764 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara764 grafico /tmp/ara764-grafico-check.svg
	diff assets/grafico.svg /tmp/ara764-grafico-check.svg
	./bin/ara764 demo > /dev/null
	./bin/ara764 analisar exemplo/incidente.json > /dev/null
	./bin/ara764 analisar --json exemplo/incidente.json > /dev/null

clean:
	rm -f bin/.ara764-bin
