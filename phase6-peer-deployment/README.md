# Phase 6 — Peer Deployment

## Objective

Deploy one peer node and one CouchDB instance per organization (12 peers +
12 CouchDB instances total). Each peer runs in its own namespace with its
own MSP secrets, TLS certs, and CouchDB state database.

## Deployment Map

| Namespace | Peer Deployment | CouchDB Deployment |
|-----------|----------------|-------------------|
| org-fac-liv | facliv-peer0 | couchdb-facliv-peer0 |
| org-fac-bri | facbri-peer0 | couchdb-facbri-peer0 |
| org-wh-new | whnew-peer0 | couchdb-whnew-peer0 |
| org-wh-bir | whbir-peer0 | couchdb-whbir-peer0 |
| org-wh-lon | whlon-peer0 | couchdb-whlon-peer0 |
| org-wh-exe | whexe-peer0 | couchdb-whexe-peer0 |
| org-cli-1 | cli1-peer0 | couchdb-cli1-peer0 |
| org-cli-2 | cli2-peer0 | couchdb-cli2-peer0 |
| org-cli-3 | cli3-peer0 | couchdb-cli3-peer0 |
| org-cli-4 | cli4-peer0 | couchdb-cli4-peer0 |
| org-cli-5 | cli5-peer0 | couchdb-cli5-peer0 |
| org-cli-6 | cli6-peer0 | couchdb-cli6-peer0 |

## Step 1 — Push MSP and TLS secrets to each namespace

Before applying peer deployments, MSP and TLS secrets must exist in each
namespace. Use base64 encoding — never kubectl cp.

Example for FacLivMSP:

```powershell
# Encode cert as base64
$cert = [Convert]::ToBase64String([IO.File]::ReadAllBytes("C:\HLF-Logistics\crypto-config-v2\facliv.example.com\peers\peer0\msp\signcerts\cert.pem"))

# Create secret
kubectl create secret generic facliv-peer0-msp `
  --from-literal=cert.pem=$cert `
  -n org-fac-liv
```

Repeat for TLS certs and all 12 organizations.

## Step 2 — Deploy peers and CouchDB

```powershell
kubectl apply -f peer-org-fac-liv.yaml
kubectl apply -f peer-org-fac-bri.yaml
kubectl apply -f peer-org-wh-new.yaml
kubectl apply -f peer-org-wh-bir.yaml
kubectl apply -f peer-org-wh-lon.yaml
kubectl apply -f peer-org-wh-exe.yaml
kubectl apply -f peer-org-cli-1.yaml
kubectl apply -f peer-org-cli-2.yaml
kubectl apply -f peer-org-cli-3.yaml
kubectl apply -f peer-org-cli-4.yaml
kubectl apply -f peer-org-cli-5.yaml
kubectl apply -f peer-org-cli-6.yaml
```

Expected result: deployment.apps/XXX-peer0 created for each namespace.

## Step 3 — Verify all peers are Running

```powershell
kubectl get pods --all-namespaces | findstr "peer0"
```

Expected result: 12 peer pods and 12 CouchDB pods all showing 1/1 Running.

## Step 4 — Verify peer version

```powershell
kubectl exec -n org-fac-liv deployment/facliv-peer0 -- peer version
```

Expected result:
peer:
Version: 2.4.7
Commit SHA: df9c661
Go version: go1.18.7
OS/Arch: linux/amd64

## Step 5 — Verify CouchDB

```powershell
kubectl exec -n org-fac-liv deployment/couchdb-facliv-peer0 -- curl -s http://localhost:5984
```

Expected result: CouchDB welcome JSON with version 3.2.1

## Important Notes

- Each peer deployment YAML includes init containers that:
  1. Copy MSP material from secrets to the peer volume
  2. Verify CouchDB is reachable before peer starts
  3. Initialize the CCaaS connection (ccaas-run-init)
- Peer deployment files were extracted directly from the live cluster
- CouchDB uses a dedicated PVC per peer for state database persistence
- LEDGER_STATE_COUCHDBCONFIG_COUCHDBADDRESS points to the CouchDB
  ClusterIP service within the same namespace

## Next Phase

Proceed to [Phase 7 — Orderer Deployment](../phase7-orderer-deployment/README.md)
