# Cloud Build triggers

Each row is one Cloud Build trigger in `us-central1`, all sharing the root
`cloudbuild.yaml` with per-trigger substitutions. A trigger's
`includedFiles` is scoped to that service's own directory, so a merged PR
only ever builds and deploys the service(s) it actually touched -- never
all of them together.

West1 API server: `8.231.147.71` &nbsp;&nbsp; Central1 API server: `35.238.241.117`

| Service | Cluster | Namespace | Build dir | Trigger name |
|---|---|---|---|---|
| shippingservice | west1 | shipsnlabels | src/shippingservice | shippingservice-build-push |
| cartservice | west1 | cart | src/cartservice/src | cartservice-west1-build-push |
| cartservice | central1 | cart | src/cartservice/src | cartservice-central1-build-push |
| productcatalogservice | west1 | catalog | src/productcatalogservice | productcatalogservice-west1-build-push |
| productcatalogservice | central1 | catalog | src/productcatalogservice | productcatalogservice-central1-build-push |
| checkoutservice | west1 | cxo | src/checkoutservice | checkoutservice-west1-build-push |
| checkoutservice | central1 | cxo | src/checkoutservice | checkoutservice-central1-build-push |
| frontend | west1 | frontend | src/frontend | frontend-west1-build-push |
| frontend | central1 | frontend | src/frontend | frontend-central1-build-push |
| recommendationservice | west1 | p13n | src/recommendationservice | recommendationservice-west1-build-push |
| recommendationservice | central1 | p13n | src/recommendationservice | recommendationservice-central1-build-push |
| currencyservice | west1 | pno | src/currencyservice | currencyservice-west1-build-push |
| currencyservice | central1 | pno | src/currencyservice | currencyservice-central1-build-push |
| emailservice | west1 | smartcomms | src/emailservice | emailservice-west1-build-push |
| emailservice | central1 | smartcomms | src/emailservice | emailservice-central1-build-push |
| paymentservice | west1 | upp | src/paymentservice | paymentservice-west1-build-push |
| adservice | central1 | p13n | src/adservice | adservice-central1-build-push |

Not wired up: `loadgenerator` (test tool, not an app service) and
`shoppingassistantservice` (not currently deployed to either cluster).

Each trigger's RBAC (ServiceAccount + Role + RoleBinding, scoped to
`get`/`patch` on exactly that one Deployment) lives in
`ci/<service>-<cluster>-deployer-rbac.yaml` (shippingservice's is
`ci/shipping-deployer-rbac.yaml`). The resulting token and the cluster's CA
cert are stored in Secret Manager as `<service>-<cluster>-deployer-token`
and `<cluster>-ca-crt`, readable only by the `shipping-build-trigger`
Cloud Build service account.
