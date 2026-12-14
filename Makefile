.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara433-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara433 demo

grafico:
	./bin/ara433 grafico assets/grafico.svg

serve:
	./bin/ara433 serve

assets:
	python3 tools/make_gifs.py

check: test
	./bin/ara433 grafico /tmp/ara433-grafico-check.svg
	diff assets/grafico.svg /tmp/ara433-grafico-check.svg
	./bin/ara433 demo > /dev/null

clean:
	rm -f bin/.ara433-bin
