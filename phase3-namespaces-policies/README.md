# Phase 3 — Namespaces and Network Policies

## Objective

Create 15 Kubernetes namespaces (one per organization plus infrastructure)
and apply zero-trust network policies so that only explicitly authorized
cross-namespace traffic is permitted.

## Namespaces Created (15)

| Namespace | Role |
|-----------|------|
| org-admin | Root CA + fabric-tools |
| org-orderer | Orderer node |
| org-chaincode | CCaaS chaincode pod |
| org-fac-liv | FacLivMSP peer + CouchDB |
| org-fac-bri | FacBriMSP peer + CouchDB |
| org-wh-new | WhNewMSP peer + CouchDB |
| org-wh-bir | WhBirMSP peer + CouchDB |
| org-wh-lon | WhLonMSP peer + CouchDB |
| org-wh-exe | WhExeMSP peer + CouchDB |
| org-cli-1 | Cli1MSP peer + CouchDB |
| org-cli-2 | Cli2MSP peer + CouchDB |
| org-cli-3 | Cli3MSP peer + CouchDB |
| org-cli-4 | Cli4MSP peer + CouchDB |
| org-cli-5 | Cli5MSP peer + CouchDB |
| org-cli-6 | Cli6MSP peer + CouchDB |

## Step 1 — Apply namespaces

```powershell
kubectl apply -f namespaces.yaml
```

Expected result: 15 lines of `namespace/org-XXX created`

Verify:

```powershell
kubectl get namespaces | findstr "org-"
```

## Step 2 — Apply network policies per namespace

```powershell
kubectl apply -f netpol-org-admin.yaml
kubectl apply -f netpol-org-orderer.yaml
kubectl apply -f netpol-org-chaincode.yaml
kubectl apply -f netpol-org-fac-liv.yaml
kubectl apply -f netpol-org-fac-bri.yaml
kubectl apply -f netpol-org-wh-new.yaml
kubectl apply -f netpol-org-wh-bir.yaml
kubectl apply -f netpol-org-wh-lon.yaml
kubectl apply -f netpol-org-wh-exe.yaml
kubectl apply -f netpol-org-cli-1.yaml
kubectl apply -f netpol-org-cli-2.yaml
kubectl apply -f netpol-org-cli-3.yaml
kubectl apply -f netpol-org-cli-4.yaml
kubectl apply -f netpol-org-cli-5.yaml
kubectl apply -f netpol-org-cli-6.yaml
```

Expected result: networkpolicy created/configured for each namespace.

## Step 3 — Verify network policies

```powershell
kubectl get networkpolicies --all-namespaces | findstr "org-"
```

Expected result: At least one default-deny policy per namespace plus
org-specific allow rules.

## Important Notes

- Every namespace starts with a default-deny-all policy
- Cross-namespace traffic is only allowed where explicitly needed
  (peer↔orderer, peer↔chaincode, peer↔CouchDB)
- No `kubectl cp` is used anywhere — file transfers use base64 encoding
- Network policies were extracted from a live cluster and reflect the
  exact rules used during testing

## Next Phase

Proceed to [Phase 4 — CA Deployment](../phase4-ca-deployment/README.md)
