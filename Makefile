.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara866-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara866 demo

grafico:
	./bin/ara866 grafico assets/grafico.svg

serve:
	./bin/ara866 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara866 grafico /tmp/ara866-grafico-check.svg
	diff assets/grafico.svg /tmp/ara866-grafico-check.svg
	./bin/ara866 cuesheet exemplo/cena-demo.json > /dev/null
	./bin/ara866 demo > /dev/null

clean:
	rm -f bin/.ara866-bin
