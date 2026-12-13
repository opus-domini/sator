.PHONY: ci-fast ci-full typecheck lint test docs-check build run dev clean
ci-fast: typecheck lint test docs-check build

ci-full: ci-fast
	node --test test-build/service.test.mjs

typecheck:
	npm run typecheck

lint:
	npm run lint

test:
	npm test

docs-check:
	npm run docs:check

build:
	npm run build

run: build
	npm start

dev:
	npm run dev

clean:
	rm -rf dist .work/tmp
