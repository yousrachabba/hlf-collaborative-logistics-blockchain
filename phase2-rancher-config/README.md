# Phase 2 — Rancher Desktop Configuration

## Objective

Configure Rancher Desktop networking and DNS so that Kubernetes pods can
resolve Hyperledger Fabric TLS hostnames (*.example.com) to internal
cluster services.

## Step 1 — Verify Rancher Desktop settings

Confirm in Rancher Desktop > Preferences > Kubernetes:
- Version: 1.25.16
- Runtime: dockerd (moby)
- Memory: 16384 MB
- CPUs: 8

## Step 2 — Add Windows hosts file entries

Open PowerShell as Administrator:

```powershell
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 orderer0.orderer.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.facliv.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.facbri.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.whnew.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.whnew.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.whbir.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.whlon.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.whexe.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.cli1.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.cli2.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.cli3.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.cli4.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.cli5.example.com"
Add-Content -Path "C:\Windows\System32\drivers\etc\hosts" -Value "127.0.0.1 peer0.cli6.example.com"
```

These entries are required for Caliper to connect to peers via port-forward
using TLS certificates that reference example.com hostnames.

## Step 3 — Verify CoreDNS is running

```powershell
kubectl get pods -n kube-system | findstr coredns
```

Expected result:
coredns-XXXXXXXXX-XXXXX   1/1   Running   X   Xd

## Step 4 — Verify cluster is healthy

```powershell
kubectl get nodes
kubectl get pods --all-namespaces | findstr -v "Running\|Completed"
```

Expected result: Node in Ready state, no pods in Error or CrashLoop.

## Note on CoreDNS rewrites

During Phase 9 (chaincode deployment), CoreDNS will be patched with rewrite
rules that map *.example.com hostnames to Kubernetes service DNS names.
The updated CoreDNS configmap is included in:
`../phase9-chaincode-deployment/chaincode/coredns-fabric-updated.yaml`

## Next Phase

Proceed to [Phase 3 — Namespaces and Network Policies](../phase3-namespaces-policies/README.md)
