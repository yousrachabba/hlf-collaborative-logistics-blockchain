# Phase 7 — Orderer Deployment

## Objective

Deploy a single Raft orderer node using the Channel Participation API
(no system channel, no genesis block bootstrap). The orderer serves all
5 channels and is the only orderer in the network.

## Files in This Phase

| File | Purpose |
|------|---------|
| orderer-deployment.yaml | Orderer Deployment, Service, ConfigMap |
| orderer-services.yaml | Orderer ClusterIP and admin services |
| orderer-env.json | Orderer container environment variables |

## Orderer Configuration Summary

| Parameter | Value |
|-----------|-------|
| Image | hyperledger/fabric-orderer:2.4.7 |
| Namespace | org-orderer |
| Consensus | etcdraft (Raft) |
| Bootstrap method | none (Channel Participation API) |
| Admin port | 7053 |
| gRPC port | 7050 |
| MSP | OrdererMSP |

## Step 1 — Push orderer MSP and TLS secrets

```powershell
# Encode orderer TLS cert
$tlsCert = [Convert]::ToBase64String(
    [IO.File]::ReadAllBytes(
        "C:\HLF-Logistics\crypto-config-v2\orderer.example.com\orderers\orderer0\tls\server.crt"
    )
)

kubectl create secret generic orderer0-tls `
    --from-literal=server.crt=$tlsCert `
    -n org-orderer
```

Repeat for MSP signcert, cacert, and TLS CA cert.

## Step 2 — Deploy the orderer

```powershell
kubectl apply -f orderer-deployment.yaml
```

Expected result:
deployment.apps/orderer0 created
service/orderer0 created

## Step 3 — Verify orderer is Running

```powershell
kubectl get pods -n org-orderer
```

Expected result: orderer0-XXXXXXX-XXXXX showing 1/1 Running.

## Step 4 — Verify orderer version

```powershell
kubectl exec -n org-orderer deployment/orderer0 -- orderer version
```

Expected result:
orderer:
Version: 2.4.7
Commit SHA: df9c661
Go version: go1.18.7
OS/Arch: linux/amd64

## Step 5 — Verify orderer admin endpoint is reachable

```powershell
kubectl port-forward svc/orderer0-orderer-example-com 7050:7050 -n org-orderer
```

Keep this running in a separate terminal during channel creation (Phase 8).

## Important Notes

- BOOTSTRAPMETHOD=none means channels are created via osnadmin after
  the orderer starts — there is no genesis block or system channel
- The orderer uses a PVC for persistent Raft log storage
- TLS is required for all peer-orderer and osnadmin communications
- orderer-env.json documents all environment variables passed to the
  orderer container for reference during reproduction

## Next Phase

Proceed to [Phase 8 — Channel Creation](../phase8-channel-creation/README.md)
