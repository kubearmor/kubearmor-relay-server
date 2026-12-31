CURDIR    := $(shell pwd)
VERSION   := latest
GOFIPS140 ?= v1.0.0

.PHONY: build
build:
	cd $(CURDIR); go mod tidy
	cd $(CURDIR); CGO_ENABLED=0 GOFIPS140=$(GOFIPS140) go build $(GOFLAGS) -o kubearmor-relay-server .

.PHONY: fips-strict
fips-strict:
	$(MAKE) build GOFLAGS="-tags=fipsstrict"

.PHONY: run
run: $(CURDIR)/kubearmor-relay-server
	cd $(CURDIR); ./kubearmor-relay-server

.PHONY: build-image
build-image:
	docker images | grep kubearmor-relay-server | awk '{print $$3}' | xargs -I {} docker rmi {}
	cd $(CURDIR); docker build -t kubearmor/kubearmor-relay-server:$(VERSION) .

.PHONY: push-image
push-image:
	cd $(CURDIR); docker push kubearmor/kubearmor-relay-server:$(VERSION)

.PHONY: clean
clean:
	cd $(CURDIR); sudo rm -f kubearmor-relay-server

.PHONY: gofmt
gofmt:
	cd $(CURDIR); gofmt -s -d $(shell find . -type f -name '*.go' -print)

.PHONY: golint
golint:
ifeq (, $(shell which golint))
	@{ \
	set -e ;\
	GOLINT_TMP_DIR=$$(mktemp -d) ;\
	cd $$GOLINT_TMP_DIR ;\
	go mod init tmp ;\
	go get -u golang.org/x/lint/golint ;\
	rm -rf $$GOLINT_TMP_DIR ;\
	}
endif
	cd $(CURDIR); golint ./...

.PHONY: gosec
gosec:
ifeq (, $(shell which gosec))
	@{ \
	go install github.com/securego/gosec/v2/cmd/gosec@latest;\
	}
endif
	cd $(CURDIR); gosec -exclude=G402,G304 ./...
