COMPOSE = docker compose -p open-rgs-local -f deploy/compose.yaml
GO = docker run --rm -v "$(CURDIR):/src:ro" -w /src -v open-rgs-go-mod:/go/pkg/mod -v open-rgs-go-build:/root/.cache/go-build -e GOFLAGS=-mod=readonly golang:1.27.5-alpine

.PHONY: build up down smoke check contracts deps test-db test-wallet
build:
	$(COMPOSE) build api
up:
	$(COMPOSE) up --build --wait
down:
	$(COMPOSE) down
smoke:
	$(COMPOSE) exec -T api wget -qO- http://127.0.0.1:8080/livez
	$(COMPOSE) exec -T api wget -qO- http://127.0.0.1:8080/readyz
deps:
	$(GO) go mod download
check: deps
	$(GO) sh -ec 'files=$$(gofmt -l .); if [ -n "$$files" ]; then echo "$$files"; exit 1; fi; go vet -tags=integration,recovery ./...; go test ./...; go build ./...'
contracts: deps
	$(GO) go test -count=1 -v ./api
test-db: deps
	sh scripts/test.sh db
test-wallet: deps
	sh scripts/test.sh wallet

DEMO = docker compose -p open-rgs-demo -f deploy/demo.yaml
.PHONY: demo demo-down e2e bench-smoke
demo:
	$(DEMO) up --build --wait
	@echo "Open http://127.0.0.1:18089 and http://127.0.0.1:18091"
demo-down:
	$(DEMO) down
e2e: deps
	sh scripts/test.sh e2e
bench-smoke: deps
	sh scripts/test.sh bench
.PHONY: admin-check test-recovery test-onboarding
.PHONY: games test-games
games:
	python3 -B examples/instant/build.py
test-games: games
	python3 -B examples/instant/test_games.py
.PHONY: storm test-storm
examples/slot-engine/node_modules/.package-lock.json: examples/slot-engine/package-lock.json examples/slot-engine/package.json
	cd examples/slot-engine && npm ci --no-audit --no-fund --ignore-scripts
storm: examples/slot-engine/node_modules/.package-lock.json
	python3 -B examples/storm-of-aether/build.py
test-storm: storm
	node --test examples/slot-engine/motion.test.mjs
	python3 -B examples/storm-of-aether/test_game.py
test-onboarding: deps test-games test-storm treat wanted tuna jammin meowntal show
	sh scripts/test.sh onboarding
	sh scripts/admin-check.sh onboarding
admin-check:
	sh scripts/admin-check.sh
test-recovery: deps
	sh scripts/test.sh recovery

.PHONY: load-smoke load-matrix
load-smoke: deps
	bash scripts/load.sh smoke 50 2
load-matrix: deps
	@set -e; for spec in 'cold 100 1' 'step 100 1' 'step 100 2' 'step 100 4' 'long 100 2' 'unlimited 100 2' 'slow 100 2' 'fault 100 2' 'step 200 2' 'step 400 2'; do bash scripts/load.sh $$spec; done

.PHONY: test-restore
test-restore: deps
	sh scripts/restore.sh

.PHONY: load-baseline load-stress load-soak
load-baseline: deps
	bash scripts/load.sh baseline 2000 2
load-stress: deps
	@set -e; for rate in 1000 2000 3000 4000 5000 6000; do bash scripts/load.sh stress $$rate 2; done
load-soak: deps
	bash scripts/load.sh soak 2000 2

.PHONY: release-check
release-check:
	python3 scripts/release.py

.PHONY: license-check
license-check:
	python3 scripts/release.py --license-check

.PHONY: treat test-treat
treat: examples/slot-engine/node_modules/.package-lock.json
	python3 -B examples/treat-bonanza/build.py
test-treat: treat
	python3 -B examples/treat-bonanza/test_game.py

.PHONY: wanted test-wanted
wanted: examples/slot-engine/node_modules/.package-lock.json
	python3 -B examples/wanted-dead-or-a-mice/build.py
test-wanted: wanted
	python3 -B examples/wanted-dead-or-a-mice/test_game.py

.PHONY: tuna test-tuna
tuna: examples/slot-engine/node_modules/.package-lock.json
	python3 -B examples/book-of-raw-tuna/build.py
test-tuna: tuna
	python3 -B examples/book-of-raw-tuna/test_game.py

.PHONY: jammin test-jammin
jammin: examples/slot-engine/node_modules/.package-lock.json
	python3 -B examples/jammin-cats/build.py
test-jammin: jammin
	python3 -B examples/jammin-cats/test_game.py

.PHONY: meowntal test-meowntal
meowntal: examples/slot-engine/node_modules/.package-lock.json
	python3 -B examples/meowntal/build.py
test-meowntal: meowntal
	python3 -B examples/meowntal/test_game.py

.PHONY: show test-show
show: examples/slot-engine/node_modules/.package-lock.json
	python3 -B examples/crazy-cat-time/build.py
test-show: show
	python3 -B examples/crazy-cat-time/test_game.py
