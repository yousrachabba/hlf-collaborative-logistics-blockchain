# Phase 4 — Certificate Authority Deployment

## Objective

Deploy one Fabric CA per organization (12 org CAs + 1 orderer CA + 1 root CA
in org-admin = 14 CAs total). Each CA issues identities exclusively for its
own MSP — no shared CAs between organizations.

## CA Deployment Map

| Namespace | CA Name | MSP Served |
|-----------|---------|------------|
| org-admin | fabric-ca-root | Root / AdminMSP |
| org-orderer | fabric-ca-orderer | OrdererMSP |
| org-fac-liv | fabric-ca-fac-liv | FacLivMSP |
| org-fac-bri | fabric-ca-fac-bri | FacBriMSP |
| org-wh-new | fabric-ca-wh-new | WhNewMSP |
| org-wh-bir | fabric-ca-wh-bir | WhBirMSP |
| org-wh-lon | fabric-ca-wh-lon | WhLonMSP |
| org-wh-exe | fabric-ca-wh-exe | WhExeMSP |
| org-cli-1 | fabric-ca-cli-1 | Cli1MSP |
| org-cli-2 | fabric-ca-cli-2 | Cli2MSP |
| org-cli-3 | fabric-ca-cli-3 | Cli3MSP |
| org-cli-4 | fabric-ca-cli-4 | Cli4MSP |
| org-cli-5 | fabric-ca-cli-5 | Cli5MSP |
| org-cli-6 | fabric-ca-cli-6 | Cli6MSP |

## Step 1 — Deploy all CAs

Apply one file per namespace. Each file contains the CA Deployment,
Service, and PVC definitions extracted from the live cluster.

```powershell
kubectl apply -f ca-org-admin.yaml
kubectl apply -f ca-org-orderer.yaml
kubectl apply -f ca-org-fac-liv.yaml
kubectl apply -f ca-org-fac-bri.yaml
kubectl apply -f ca-org-wh-new.yaml
kubectl apply -f ca-org-wh-bir.yaml
kubectl apply -f ca-org-wh-lon.yaml
kubectl apply -f ca-org-wh-exe.yaml
kubectl apply -f ca-org-cli-1.yaml
kubectl apply -f ca-org-cli-2.yaml
kubectl apply -f ca-org-cli-3.yaml
kubectl apply -f ca-org-cli-4.yaml
kubectl apply -f ca-org-cli-5.yaml
kubectl apply -f ca-org-cli-6.yaml
```

Expected result: deployment.apps/fabric-ca-XXX created for each namespace.

## Step 2 — Verify all CAs are Running

```powershell
kubectl get pods --all-namespaces | findstr "fabric-ca"
```

Expected result: 14 pods all showing 1/1 Running.

## Step 3 — Verify CA version

```powershell
kubectl exec -n org-fac-liv deployment/fabric-ca-fac-liv -- fabric-ca-server version
```

Expected result:
fabric-ca-server:
Version: 1.5.5
Go version: go1.18.2
OS/Arch: linux/amd64

## Important Notes

- CA server config reference: `fabric-ca-server-config-facliv.yaml` in phase5
- Each CA uses a dedicated PVC for persistent storage of issued certificates
- No shared CA between any two organizations — this is what makes each
  MSP cryptographically independent
- The root CA in org-admin signs the intermediate CA certs for each org CA

## Next Phase

Proceed to [Phase 5 — Crypto Generation](../phase5-crypto-generation/README.md)
