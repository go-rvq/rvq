# Verificação do que está saudável hoje. Rode `make check` ANTES DE COMMITAR.
#
# O repositório tem pacotes quebrados de longa data — o que sobrou das
# estruturas antigas `github.com/go-rvq/{admin,web,x}`. Eles NÃO entram aqui:
# `check` cobre o que passa, para que uma falha signifique de fato uma
# regressão sua. O admin/media/vips exige a libvips (libvips-dev) instalada; o
# teste do storage S3 só fala com um bucket de verdade quando QOR_AWS_* estão
# definidas (sem elas, pula).

GO ?= go
BUN ?= bun

# Pacotes Go com testes que passam.
GO_TEST_PKGS := \
	./web/... \
	./x/exchange \
	./x/i18n \
	./x/perm \
	./x/login \
	./x/dbtest \
	./x/memlimit \
	./x/mediaguard/... \
	./admin/login \
	./admin/utils/uuidkey \
	./admin/l10n \
	./x/packages/db-tools \
	./admin/presets \
	./admin/presets/integration \
	./admin/presets/fields/schemaform \
	./admin/presets/tests/... \
	./admin/presets/gorm2op/... \
	./admin/activity/... \
	./admin/pagebuilder \
	./admin/publish \
	./admin/example/integration \
	./admin/docs/docsrc/examples/examples_presets \
	./admin/docs/docsrc/examples/examples_admin \
	./admin/docs/docsrc/examples/examples_admin/publish_test \
	./admin/pagebuilder/example \
	./admin/worker/integration_test \
	./admin/media/integration \
	./admin/media/storage/... \
	./admin/media/media_library \
	./admin/seo \
	./admin/packages/... \
	./thirdpart/...

# Pacotes que precisam apenas compilar: sem testes próprios, mais as fixtures
# dos testes de integração.
GO_BUILD_PKGS := \
	./cmd/... \
	./web/... \
	./admin/docs/... \
	./admin/l10n/... \
	./admin/login/... \
	./admin/microsite/... \
	./admin/docs/docsrc/examples/examples_presets \
	./admin/pagebuilder/... \
	./admin/media/... \
	./admin/seo/... \
	./admin/presets \
	./admin/presets/examples \
	./admin/presets/integration \
	./admin/presets/fields/schemaform \
	./admin/packages/... \
	./thirdpart/... \
	./x/... \
	./js/api/portal \
	./js/api/vendor \
	./js/integration_tests/...

# Suítes de integração de UI (bun). Cada uma roda no seu diretório, onde está o
# bunfig.toml com o preload que os testes de DOM precisam.
BUN_TEST_DIRS := js/integration_tests/admin/presets

.PHONY: check check-fmt check-go check-ui

check: check-fmt check-go check-ui
	@echo "✓ check ok"

check-fmt:
	@echo "== gofmt =="
	@out=$$(gofmt -s -l admin cmd web thirdpart x js/api 2>/dev/null); \
	if [ -n "$$out" ]; then echo "arquivos não formatados:"; echo "$$out"; exit 1; fi

# RVQ_TEST_DB: the params of a PostgreSQL (key=value) for the tests that open
# their database by x/dbtest — each a schema of its own, dropped after —;
# empty, those run on SQLite (dbtest.Open) or are skipped (dbtest.Postgres).
# make check RVQ_TEST_DB="user=… dbname=… host=… port=… sslmode=disable".
export RVQ_TEST_DB

check-go:
	@echo "== go build =="
	$(GO) build $(GO_BUILD_PKGS)
	@echo "== go test =="
	$(GO) test $(GO_TEST_PKGS)

check-ui:
	@echo "== bun test (integração de UI) =="
	@# o servidor Go dos testes é compilado antes: a suíte o compila de novo no
	@# beforeAll (5s de limite), e ali ele só pode reaproveitar o cache.
	$(GO) build -o .tmp/presets_testserver ./js/integration_tests/admin/presets/server
	@for d in $(BUN_TEST_DIRS); do \
		echo "-- $$d"; \
		(cd $$d && $(BUN) test) || exit 1; \
	done
	@echo "-- js/portal (vitest)"
	@cd js/portal && npx vitest run

# O servidor de e-mail do desenvolvimento e dos testes (cmd/mailtest, pacote
# admin/packages/mail-sender/mailtest): SMTP e IMAP em memória, nada sai da
# máquina. A aplicação manda para ele com RVQ_MAIL_SMTP=$(MAIL_SMTP); cada
# e-mail recebido aparece aqui; a caixa de qualquer endereço se lê por IMAP em
# $(MAIL_IMAP), senha "test". Ctrl-C encerra.
MAIL_SMTP ?= 127.0.0.1:2525
MAIL_IMAP ?= 127.0.0.1:1143

.PHONY: mail-dev
mail-dev:
	$(GO) run ./cmd/mailtest -smtp $(MAIL_SMTP) -imap $(MAIL_IMAP)
