# ARA 144 — Economia Essencial
.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara144-bin .

test:
	go vet ./...
	go test ./... -count=1 -v

demo:
	./bin/ara144 demo

grafico:
	./bin/ara144 grafico assets/grafico.svg

serve:
	./bin/ara144 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara144 grafico /tmp/ara144-grafico-check.svg
	diff assets/grafico.svg /tmp/ara144-grafico-check.svg
	./bin/ara144 demo > /dev/null
	./bin/ara144 simular exemplo/mercado.json > /dev/null

clean:
	rm -f bin/.ara144-bin
