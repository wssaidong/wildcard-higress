# Image URL to use all building/pushing image targets
IMG ?= wildcard-higress:latest

# ENVTEST_K8S_VERSION refers to the version of kubebuilder assets to
# download by envtest binary.
ENVTEST_K8S_VERSION = 1.29.0

# Get the currently used golang install path (in GOPATH/bin).
GOPATH ?= $(shell go env GOPATH)
GOENV ?= GOPROXY=https://goproxy.cn,direct

# Setting SHELL to bash allows bash commands to be executed by recipes.
# Options are set to exit when a recipe line exits non-zero.
SHELL = /usr/bin/env bash -o pipefail
.SHELLFLAGS = -ec

.PHONY: all
all: build

##@ General

# The help target prints out all targets with their descriptions organized
# beneath their categories. The categories are represented by ##@ and the
# target descriptions by ###. Binary to be replaced.
.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

.PHONY: manifests
manifests: controller-gen ## Generate WebhookConfiguration, ClusterRole objects for the Kubernetes API.
	$(CONTROLLER_GEN) rbac:roleName=wildcard-higress-controller role="role.yaml"

.PHONY: generate
generate: controller-gen ## Generate code containing DeepCopy, DeepCopyInto, and DeepCopyObject method.
	$(CONTROLLER_GEN) object:headerFile="hack/boilerplate.go.txt" paths="./..."

.PHONY: vet
vet: ## Run go vet against code.
	go vet ./...

.PHONY: test
test: manifests generate envtest ## Run tests.
	KUBEBUILDER_ASSETS=$(shell $(ENVTEST) use $(ENVTEST_K8S_VERSION) --bin-dir $(LOCALBIN) -p path) go test ./... -v

##@ Build

.PHONY: build
build: manifests generate ## Build manager binary for current platform.
	go $(GOENV) build -o bin/manager main.go

.PHONY: build-linux
build-linux: ## Build manager binary for Linux.
	CGO_ENABLED=0 GOOS=linux GOARCH=$(GOARCH) go $(GOENV) build -o bin/manager main.go

.PHONY: run
run: ## Run a controller from your host.
	go $(GOENV) run ./main.go

.PHONY: docker-build
docker-build: ## Build docker image with the manager.
	DOCKER_BUILDKIT=1 docker build -t $(IMG) .

.PHONY: docker-push
docker-push: ## Push docker image with the manager.
	docker push $(IMG)

##@ Deployment

.PHONY: install
install: ## Install CRDs into the K8s cluster specified in ~/.kube/config.
	kubectl apply -f config/crds/

.PHONY: uninstall
uninstall: ## Uninstall CRDs from the K8s cluster specified in ~/.kube/config.
	kubectl delete -f config/crds/

.PHONY: deploy
deploy: manifests kustomize ## Deploy controller to the K8s cluster specified in ~/.kube/config.
	cd config/manager && $(KUSTOMIZE) edit set image controller=$(IMG)
	$(KUSTOMIZE) build config/default | kubectl apply -f -
	kubectl set env deployment wildcard-higress-controller -n higress-manager GOPROXY=https://goproxy.cn,direct

.PHONY: undeploy
undeploy: ## Undeploy controller from the K8s cluster specified in ~/.kube/config.
	$(KUSTOMIZE) build config/default | kubectl delete -f -

##@ Build Dependencies

.PHONY: controller-gen
controller-gen: $(LOCALBIN) ## Download controller-gen locally if necessary.
	$(call go-install-tool,$(CONTROLLER_GEN),sigs.k8s.io/controller-tools/cmd/controller-gen@v0.14.0)

.PHONY: envtest
envtest: $(LOCALBIN) ## Download envtest-setup locally if necessary.
	$(call go-install-tool,$(ENVTEST),sigs.k8s.io/controller-runtime/tools/setup-envtest@release-0.17)

.PHONY: kustomize
kustomize: $(LOCALBIN) ## Download kustomize locally if necessary.
	$(call go-install-tool,$(KUSTOMIZE),sigs.k8s.io/kustomize/kustomize/v5@v5.3.0)

# go-install-tool will 'go install' any package with binary name tool-name.
define go-install-tool
@[ -f "$(1)" ] || { \
	set -e; \
	tool_binary=$$(echo "$(1)" | sed 's,.*/,,;s/v.*$$//'); \
	echo "Downloading $(2)"; \
	GOBIN=$(LOCALBIN) go install $(2); \
	mv "$$(go env GOPATH)/bin/$$tool_binary" $(1); \
}
endef

LOCALBIN ?= $(shell pwd)/bin
$(LOCALBIN):
	mkdir -p $(LOCALBIN)

##@ Helm

.PHONY: helm-install
helm-install: ## Install Helm chart to the K8s cluster.
	helm install wildcard-higress ./charts/wildcard-higress -n higress-manager --create-namespace

.PHONY: helm-upgrade
helm-upgrade: ## Upgrade Helm chart in the K8s cluster.
	helm upgrade wildcard-higress ./charts/wildcard-higress -n higress-manager

.PHONY: helm-uninstall
helm-uninstall: ## Uninstall Helm chart from the K8s cluster.
	helm uninstall wildcard-higress -n higress-manager

.PHONY: helm-template
helm-template: ## Render Helm templates locally.
	helm template wildcard-higress ./charts/wildcard-higress

.PHONY: helm-lint
helm-lint: ## Lint Helm chart.
	helm lint ./charts/wildcard-higress

##@ Docker

.PHONY: docker-build-local
docker-build-local: ## Build docker image for current platform (faster).
	DOCKER_BUILDKIT=1 docker build --load -t $(IMG) .

.PHONY: docker-buildx
docker-buildx: ## Enable docker buildx for multi-platform builds.
	docker buildx create --name wildcard-higress-builder || true
	docker buildx use wildcard-higress-builder
	docker buildx inspect --bootstrap

.PHONY: docker-build-arm64
docker-build-arm64: ## Build docker image for ARM64 only.
	DOCKER_BUILDKIT=1 docker buildx build --platform linux/arm64 --load -t $(IMG) .

.PHONY: docker-build-amd64
docker-build-amd64: ## Build docker image for AMD64 only.
	DOCKER_BUILDKIT=1 docker buildx build --platform linux/amd64 --load -t $(IMG) .

.PHONY: docker-publish
docker-publish: docker-buildx ## Build and push multi-architecture Docker images.
	docker buildx build --platform linux/amd64,linux/arm64 -t $(IMG) --push .

##@ Cleanup

.PHONY: clean
clean: ## Clean up build artifacts and binaries.
	rm -rf bin/
	rm -f manager
	go clean -cache
