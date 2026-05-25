CLUSTER_NAME=go-balance
NAMESPACE=go-balance
APP_IMAGE=go-balance-app:fake
LB_IMAGE=go-balance-lb:fake

.PHONY: cluster-create
cluster-create:
	k3d cluster create $(CLUSTER_NAME)

.PHONY: cluster-delete
cluster-delete:
	k3d cluster delete $(CLUSTER_NAME)

.PHONY: docker-build
docker-build:
	docker build -t $(APP_IMAGE) ./app
	docker build -t $(LB_IMAGE) -f ./lb/Dockerfile .

.PHONY: image-import
image-import:
	k3d image import $(APP_IMAGE) -c $(CLUSTER_NAME)
	k3d image import $(LB_IMAGE) -c $(CLUSTER_NAME)

.PHONY: deploy
deploy:
	kubectl apply -k k8s

.PHONY: status
status:
	kubectl get all -n $(NAMESPACE)

.PHONY: logs-lb
logs-lb:
	kubectl logs -n $(NAMESPACE) deployment/lb -f

.PHONY: port-forward
port-forward:
	kubectl port-forward -n $(NAMESPACE) svc/lb 3000:3000

.PHONY: restart
restart:
	kubectl rollout restart deployment/app1 -n $(NAMESPACE)
	kubectl rollout restart deployment/app2 -n $(NAMESPACE)
	kubectl rollout restart deployment/app3 -n $(NAMESPACE)
	kubectl rollout restart deployment/app4 -n $(NAMESPACE)
	kubectl rollout restart deployment/lb -n $(NAMESPACE)

.PHONY: local-up
local-up: cluster-create docker-build image-import deploy status