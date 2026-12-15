.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara612-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara612 demo

grafico:
	./bin/ara612 grafico assets/grafico.svg

serve:
	./bin/ara612 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara612 grafico /tmp/ara612-grafico-check.svg
	diff assets/grafico.svg /tmp/ara612-grafico-check.svg
	./bin/ara612 demo > /dev/null
	./bin/ara612 processar exemplo/formulario.json exemplo/respostas.json > /dev/null

clean:
	rm -f bin/.ara612-bin
