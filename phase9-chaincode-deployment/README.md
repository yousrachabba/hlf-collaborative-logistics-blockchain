# Phase 9 — Chaincode Deployment (CCaaS)

## Objective

Build and deploy the unified logistics chaincode as a Chaincode-as-a-Service
(CCaaS) pod running in the org-chaincode namespace. Install, approve, and
commit the chaincode on all 5 channels with per-org PDC collections.

## Files in This Phase

| File | Purpose |
|------|---------|
| chaincode-deployment.yaml | CCaaS Kubernetes Deployment + Service |
| chaincode-pod-structure.txt | CCaaS pod filesystem layout |
| chaincode/logistics_operations.go | Main chaincode — all business logic |
| chaincode/logistics_chaincode.go | Chaincode entry point (main) |
| chaincode/go.mod | Go module dependencies |
| chaincode/Dockerfile | CCaaS container build instructions |
| chaincode/metadata.json | Chaincode package metadata |
| chaincode/connection.json | CCaaS connection config (address + TLS) |
| chaincode/collections_factories_h.json | PDC for factories-horizontal-channel |
| chaincode/collections_factory_warehouse_v.json | PDC for factory-warehouse-v-channel |
| chaincode/collections_warehouses_h.json | PDC for warehouses-horizontal-channel |
| chaincode/collections_warehouse_client_v.json | PDC for warehouse-client-v-channel |
| chaincode/collections_clients_h.json | PDC for clients-horizontal-channel |
| chaincode/coredns-fabric-updated.yaml | Updated CoreDNS configmap with rewrites |
| chaincode/network-policies-chaincode.yaml | Network policies for org-chaincode |
| chaincode/network-policies-orderer-v2.yaml | Updated orderer network policies |

## Chaincode Details

| Parameter | Value |
|-----------|-------|
| Name | logistics-operations-cc-v2 |
| Version | 2.0 |
| Sequence | 2 |
| Language | Go 1.18 |
| Mode | CCaaS (gRPC, port 9999) |
| Namespace | org-chaincode |
| fabric-contract-api-go | 1.2.1 |
| fabric-chaincode-go | 0.0.0-20230228194215-b84622ba6a7a |

## Private Data Collections (12 total — one per MSP)

| Collection | MSP | Channel |
|------------|-----|---------|
| CostsLIV | FacLivMSP | factories-horizontal-channel |
| CostsBRI | FacBriMSP | factories-horizontal-channel |
| PricingNEW | WhNewMSP | warehouses-horizontal-channel |
| PricingBIR | WhBirMSP | warehouses-horizontal-channel |
| PricingLON | WhLonMSP | warehouses-horizontal-channel |
| PricingEXE | WhExeMSP | warehouses-horizontal-channel |
| BudgetsCLI1 | Cli1MSP | clients-horizontal-channel |
| BudgetsCLI2 | Cli2MSP | clients-horizontal-channel |
| BudgetsCLI3 | Cli3MSP | clients-horizontal-channel |
| BudgetsCLI4 | Cli4MSP | clients-horizontal-channel |
| BudgetsCLI5 | Cli5MSP | clients-horizontal-channel |
| BudgetsCLI6 | Cli6MSP | clients-horizontal-channel |

## Step 1 — Build the chaincode Docker image

```powershell
cd chaincode
docker build -t logistics-cc-v2:latest .
```

Expected result: Successfully built image logistics-cc-v2:latest

## Step 2 — Apply CoreDNS rewrites

```powershell
kubectl apply -f chaincode\coredns-fabric-updated.yaml
kubectl rollout restart deployment/coredns -n kube-system
```

Expected result: coredns deployment restarted with new rewrite rules.

## Step 3 — Deploy the CCaaS pod

```powershell
kubectl apply -f chaincode-deployment.yaml
kubectl apply -f chaincode\network-policies-chaincode.yaml
kubectl apply -f chaincode\network-policies-orderer-v2.yaml
```

Expected result:
deployment.apps/logistics-cc-v2 created
service/logistics-cc-v2-svc created

## Step 4 — Verify CCaaS pod is running

```powershell
kubectl get pods -n org-chaincode
```

Expected result: logistics-cc-v2-XXXXXXX-XXXXX showing 1/1 Running.

## Step 5 — Package and install chaincode on all peers

```powershell
# Package the chaincode (use connection.json for CCaaS mode)
peer lifecycle chaincode package logistics-cc-v2.tar.gz `
    --path chaincode/ `
    --lang golang `
    --label logistics-operations-cc-v2
```

Install on each peer (repeat for all 12 peers):

```powershell
$env:CORE_PEER_ADDRESS = "peer0.facliv.example.com:7061"
$env:CORE_PEER_LOCALMSPID = "FacLivMSP"
peer lifecycle chaincode install logistics-cc-v2.tar.gz
```

## Step 6 — Approve chaincode per org per channel

Each org must approve the chaincode definition on each channel it belongs to.
Example for FacLivMSP on factory-warehouse-v-channel:

```powershell
peer lifecycle chaincode approveformyorg `
    -o orderer0.orderer.example.com:7050 `
    --channelID factory-warehouse-v-channel `
    --name logistics-operations-cc-v2 `
    --version 2.0 `
    --sequence 2 `
    --collections-config chaincode\collections_factory_warehouse_v.json `
    --tls --cafile orderer-tls-ca.pem `
    --package-id $PACKAGE_ID
```

## Step 7 — Commit chaincode per channel

Once all member orgs have approved:

```powershell
peer lifecycle chaincode commit `
    -o orderer0.orderer.example.com:7050 `
    --channelID factory-warehouse-v-channel `
    --name logistics-operations-cc-v2 `
    --version 2.0 `
    --sequence 2 `
    --collections-config chaincode\collections_factory_warehouse_v.json `
    --tls --cafile orderer-tls-ca.pem
```

Repeat for all 5 channels with their respective collection config files.

## Step 8 — Verify chaincode is committed

```powershell
peer lifecycle chaincode querycommitted `
    --channelID factory-warehouse-v-channel `
    --name logistics-operations-cc-v2
```

Expected result:
Committed chaincode definition for chaincode
logistics-operations-cc-v2 on channel factory-warehouse-v-channel:
Version: 2.0, Sequence: 2, ...

## Step 9 — Seed PDC data (InitLedger)

Each org must run InitLedger from its own peer to seed its exclusive PDC:

```powershell
# FacLivMSP seeds CostsLIV collection
peer chaincode invoke `
    -o orderer0.orderer.example.com:7050 `
    --channelID factories-horizontal-channel `
    --name logistics-operations-cc-v2 `
    --tls --cafile orderer-tls-ca.pem `
    -c '{"function":"StorePrivateCosts","Args":["FAC-LIV"]}' `
    --transient "{\"costs\":\"{\\\"unitCost\\\":52.3,\\\"margin\\\":18}\"}"
```

## Important Notes

- CCaaS mode means the chaincode binary runs as a separate K8s pod
  and communicates with peers via gRPC — not embedded in the peer
- CGO_ENABLED=0 is set in the Dockerfile for a static Go binary
  compatible with Alpine Linux
- Each channel has its own PDC collection config file — the collection
  policy must only reference MSPs that are members of that channel
- Sequence 2 reflects this being the second chaincode lifecycle
  (sequence 1 was the v1 network — now deleted)
- --waitForEvent is used for all sequential dependent invocations

## Next Steps

Run functional tests:
See `../tests/Tests_Plan_and_Results.docx`

Run Caliper benchmark:
See `../caliper/README.md`
