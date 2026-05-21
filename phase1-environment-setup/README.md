# Phase 1 — Environment Setup

## Prerequisites

| Software | Version | Download |
|----------|---------|---------|
| Windows 10/11 | — | — |
| Rancher Desktop | 1.20.0 | https://rancherdesktop.io |
| Git | 2.43.0 | https://git-scm.com |
| Go | 1.18+ | https://go.dev/dl |
| Node.js | 20.10.0 | https://nodejs.org |
| kubectl | 1.32.1 | bundled with Rancher Desktop |

## Hardware Requirements

- RAM: 16 GB minimum (12 GB allocated to Rancher Desktop)
- CPU: 8 cores recommended
- Disk: 50 GB free space

## Step 1 — Install Rancher Desktop

Download and install Rancher Desktop 1.20.0.
During installation, select:
- Container runtime: dockerd (moby)
- Kubernetes: enabled

## Step 2 — Configure Rancher Desktop

Open Rancher Desktop > Preferences:
- Kubernetes version: 1.25.16
- Container runtime: dockerd (moby)
- Memory: 16 GB
- CPUs: 8

Wait for Kubernetes to show status: Running.

## Step 3 — Verify kubectl

```powershell
kubectl version
kubectl get nodes
```

Expected result:
Client Version: v1.32.1
Server Version: v1.25.16+k3s4
NAME     STATUS   ROLES                  AGE   VERSION
laptop   Ready    control-plane,master   Xd    v1.25.16+k3s4

## Step 4 — Install Go

Download Go 1.18+ from https://go.dev/dl and install.
Verify:

```powershell
go version
```

Expected result: `go version go1.18.x windows/amd64`

## Step 5 — Install Node.js

Download Node.js 20.10.0 LTS from https://nodejs.org and install.
Verify:

```powershell
node --version
npm --version
```

Expected result: `v20.10.0` and `10.2.3`

## Step 6 — Install Helm

```powershell
choco install kubernetes-helm
```

Or download from https://helm.sh/docs/intro/install/
Verify:

```powershell
helm version --short
```

Expected result: `v3.17.0`

## Next Phase

Proceed to [Phase 2 — Rancher Configuration](../phase2-rancher-config/README.md)
