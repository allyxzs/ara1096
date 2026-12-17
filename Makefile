.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1096-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1096 demo
grafico:
	./bin/ara1096 grafico assets/grafico.svg
serve:
	./bin/ara1096 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1096 grafico /tmp/ara1096-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1096-grafico-check.svg
	./bin/ara1096 demo > /dev/null
	./bin/ara1096 recommend exemplo/perfil.json > /dev/null
clean:
	rm -f bin/.ara1096-bin
