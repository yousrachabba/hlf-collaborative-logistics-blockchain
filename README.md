# HLF Logistics Blockchain

## Multi-Organizational Hyperledger Fabric Network for Logistics Collaboration
### 12 Independent MSPs · 5 Channels · Per-Org PDC · Kubernetes (Rancher Desktop)

[![DOI](https://zenodo.org/badge/DOI/10.5281/zenodo.19291531.svg)](https://doi.org/10.5281/zenodo.19291531)
[![License: Apache 2.0](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)
[![Fabric 2.4.7](https://img.shields.io/badge/Fabric-2.4.7-green.svg)](https://hyperledger-fabric.readthedocs.io/)
[![Kubernetes 1.25.16](https://img.shields.io/badge/Kubernetes-1.25.16-blue.svg)](https://kubernetes.io/)
[![Caliper 0.6.0](https://img.shields.io/badge/Caliper-0.6.0-orange.svg)](https://hyperledger.github.io/caliper/)

---

## Overview

This repository is the complete, reproducible deployment artifact for the paper:

> **"Blockchain for Collaborative Logistics: Bridging Theory and Practice
> in Vertical and Horizontal Integration"**
> Yousra CHABBA, Ali EL OUALIDI, Mustapha AHLAQQACH
> LARILE, ENSEM, Hassan II University, Casablanca, Morocco

The network models a UK distribution system with **2 factories, 4 warehouses,
and 6 clients** deployed as **12 fully independent MSPs** across **15 Kubernetes
namespaces** on a single cluster (Rancher Desktop, Windows). It demonstrates:

- **Vertical collaboration** — factory → warehouse → client supply chain
  coordination enforced at the protocol level
- **Horizontal collaboration** — competitor coordination at the same tier
  (factory↔factory, warehouse↔warehouse, client↔client) via dedicated channels
- **Per-organization PDC** — each MSP has its own exclusive Private Data
  Collection (CostsLIV, CostsBRI, PricingNEW … BudgetsCLI6); no tier-shared
  collections
- **Cryptographic boundary enforcement** — cross-MSP PDC access attempts return
  `{"cryptographicBoundary":true,"privateDataAccessible":false}` at the
  Fabric gossip layer, not at the chaincode level
- **MVCC behavior under load** — read-modify-write operations under concurrent
  submission exhibit Fabric's optimistic concurrency control working as designed

All artifacts were extracted from a live, fully operational cluster. The
functional test suite executed **175 CLI operations** (121 invocations + 54
queries) across 12 test blocks with 100% pass rate, alongside **3,000 Caliper
benchmark transactions** across 12 rounds — **3,175 total**.

---

## Technology Stack

| Component | Version |
|-----------|---------|
| Rancher Desktop | 1.20.0 |
| Kubernetes (k3s) | 1.25.16+k3s4 |
| kubectl | 1.32.1 |
| Helm | 3.17.0 |
| Docker / Moby | 27.3.1 |
| Hyperledger Fabric Peer | 2.4.7 |
| Hyperledger Fabric Orderer | 2.4.7 |
| Hyperledger Fabric CA | 1.5.5 |
| CouchDB | 3.2.1 |
| Go (chaincode) | 1.18 |
| fabric-contract-api-go | 1.2.1 |
| fabric-chaincode-go | 0.0.0-20230228194215-b84622ba6a7a |
| Hyperledger Caliper | 0.6.0 |
| Node.js (Caliper runtime) | 20.10.0 |
| Git | 2.43.0 |

---

## Network Architecture

```
+-------------------------------------------------------------------------+
|               Single Kubernetes Cluster (Rancher Desktop)               |
|                                                                         |
|  FACTORY TIER            WAREHOUSE TIER          CLIENT TIER            |
|  +---------------+       +---------------+       +---------------+      |
|  | org-fac-liv   |       | org-wh-new    |       | org-cli-1     |      |
|  | FacLivMSP     |       | WhNewMSP      |       | Cli1MSP       |      |
|  | peer+CouchDB  |       | peer+CouchDB  |       | peer+CouchDB  |      |
|  | PDC:CostsLIV  |       | PDC:PricingNEW|       | PDC:BudgetsCLI1      |
|  +---------------+       +---------------+       +---------------+      |
|  +---------------+       +---------------+       +---------------+      |
|  | org-fac-bri   |       | org-wh-bir    |       | org-cli-2     |      |
|  | FacBriMSP     |       | WhBirMSP      |       | Cli2MSP       |      |
|  | PDC:CostsBRI  |       | PDC:PricingBIR|       | PDC:BudgetsCLI2      |
|  +---------------+       +---------------+       +---------------+      |
|                          +---------------+       org-cli-3..6           |
|                          | org-wh-lon    |       (same pattern)         |
|                          | org-wh-exe    |                              |
|                          | PDC per org   |                              |
|                          +---------------+                              |
|                                                                         |
|  INFRASTRUCTURE                                                         |
|  +---------------+   +---------------+   +------------------+          |
|  | org-orderer   |   | org-admin     |   | org-chaincode    |          |
|  | orderer0      |   | root-ca       |   | logistics-cc-v2  |          |
|  | OrdererMSP    |   | fabric-tools  |   | (CCaaS, port 9999|          |
|  +---------------+   +---------------+   +------------------+          |
|                                                                         |
|  CHANNELS (5)                                                           |
|  factory-warehouse-v-channel    FacLivMSP+FacBriMSP+4xWhMSP           |
|  factories-horizontal-channel   FacLivMSP+FacBriMSP only              |
|  warehouses-horizontal-channel  4xWhMSP only                           |
|  warehouse-client-v-channel     4xWhMSP+6xCliMSP                      |
|  clients-horizontal-channel     6xCliMSP only                          |
+-------------------------------------------------------------------------+
```

---

## Repository Structure

```
hlf-logistics-blockchain/
|-- README.md
|-- LICENSE APACHE 2.0.md
|-- .gitignore
|
|-- phase1-environment-setup/         # Rancher Desktop install + settings
|-- phase2-rancher-config/            # Memory/CPU/K8s version config
|-- phase3-namespaces-policies/       # 15 namespaces + network policies
|-- phase4-ca-deployment/             # 12 org CAs + orderer CA + root CA
|-- phase5-crypto-generation/         # Per-org cryptogen + configtxgen
|-- phase6-peer-deployment/           # 12 peers + 12 CouchDB instances
|-- phase7-orderer-deployment/        # Orderer (Channel Participation API)
|-- phase8-channel-creation/          # 5 channels + all peers joined
|-- phase9-chaincode-deployment/      # logistics-cc-v2 CCaaS + 12 PDC collections
|
|-- caliper/                          # Benchmark
|   |-- network-config-v2.yaml
|   |-- benchconfig-v2.yaml
|   |-- connection-facliv.yaml
|   |-- connection-whnew.yaml
|   |-- connection-cli1.yaml
|   `-- workloads/
|       |-- r1-initiate-shipment-low.js
|       |-- r2-initiate-shipment-medium.js
|       |-- r3-initiate-shipment-high.js
|       |-- r4-store-private-costs-low.js
|       |-- r5-store-private-costs-medium.js
|       |-- r6-store-private-costs-variant.js
|       |-- r7-query-factory-medium.js
|       |-- r8-query-factory-high.js
|       |-- r9-query-own-pdc-medium.js
|       |-- r10-query-own-pdc-high.js
|       |-- r11-propose-capacity-share.js
|       `-- r12-store-private-budget.js
|
|-- tests/
|   `-- Tests_Plan_and_Results.docx   # Complete functional test evidence
|
`-- crypto-config-v2-structure/
    `-- structure.md                  # MSP directory layout (no private keys)
```

Each phase directory contains its own `README.md` with step-by-step PowerShell
commands, expected outputs, and verification steps.

---

## Deployment Phases

| Phase | Description | Namespaces Involved | Est. Time |
|-------|-------------|---------------------|-----------|
| 1-2 | Environment setup + Rancher Desktop config | — | 45–75 min |
| 3 | 15 namespaces + zero-trust network policies | all 15 | 60–90 min |
| 4 | 14 Fabric CAs (1 root + 1 orderer + 12 org) | org-admin + 12 orgs + org-orderer | 90–120 min |
| 5 | Crypto material per org (cryptogen + configtxgen) | — | 60–90 min |
| 6 | 12 peers + 12 CouchDB + services | 12 org namespaces | 120–180 min |
| 7 | Orderer (Channel Participation API, no system channel) | org-orderer | 45–60 min |
| 8 | 5 channels created + all 12 peers joined | — | 90–120 min |
| 9 | logistics-cc-v2 CCaaS build + install + approve + commit | org-chaincode | 120–180 min |

**Total estimated time: 9–15 hours** (first-time deployment)

---

## Namespaces (15 total)

| Namespace | Role | Contents |
|-----------|------|----------|
| org-admin | Infrastructure | Root CA, fabric-tools |
| org-orderer | Consensus | orderer0, OrdererMSP |
| org-chaincode | Chaincode | logistics-cc-v2 (CCaaS) |
| org-fac-liv | Factory — Liverpool | FacLivMSP peer, CouchDB |
| org-fac-bri | Factory — Brighton | FacBriMSP peer, CouchDB |
| org-wh-new | Warehouse — Newcastle | WhNewMSP peer, CouchDB |
| org-wh-bir | Warehouse — Birmingham | WhBirMSP peer, CouchDB |
| org-wh-lon | Warehouse — London | WhLonMSP peer, CouchDB |
| org-wh-exe | Warehouse — Exeter | WhExeMSP peer, CouchDB |
| org-cli-1 | Client 1 | Cli1MSP peer, CouchDB |
| org-cli-2 | Client 2 | Cli2MSP peer, CouchDB |
| org-cli-3 | Client 3 | Cli3MSP peer, CouchDB |
| org-cli-4 | Client 4 | Cli4MSP peer, CouchDB |
| org-cli-5 | Client 5 | Cli5MSP peer, CouchDB |
| org-cli-6 | Client 6 | Cli6MSP peer, CouchDB |

---

## Network Entities

### Factories — Independent MSPs

| Entity ID | MSP | Namespace | PDC Collection | Initial Capacity |
|-----------|-----|-----------|----------------|-----------------|
| FAC-LIV | FacLivMSP | org-fac-liv | CostsLIV | 3500 units |
| FAC-BRI | FacBriMSP | org-fac-bri | CostsBRI | 4200 units |

### Warehouses — Independent MSPs

| Entity ID | MSP | Namespace | PDC Collection | Location |
|-----------|-----|-----------|----------------|----------|
| WH-NEW | WhNewMSP | org-wh-new | PricingNEW | Newcastle |
| WH-BIR | WhBirMSP | org-wh-bir | PricingBIR | Birmingham |
| WH-LON | WhLonMSP | org-wh-lon | PricingLON | London |
| WH-EXE | WhExeMSP | org-wh-exe | PricingEXE | Exeter |

### Clients — Independent MSPs

| Entity ID | MSP | Namespace | PDC Collection |
|-----------|-----|-----------|----------------|
| CLI-1 | Cli1MSP | org-cli-1 | BudgetsCLI1 |
| CLI-2 | Cli2MSP | org-cli-2 | BudgetsCLI2 |
| CLI-3 | Cli3MSP | org-cli-3 | BudgetsCLI3 |
| CLI-4 | Cli4MSP | org-cli-4 | BudgetsCLI4 |
| CLI-5 | Cli5MSP | org-cli-5 | BudgetsCLI5 |
| CLI-6 | Cli6MSP | org-cli-6 | BudgetsCLI6 |

---

## Channel Membership

| Channel | Members | Purpose |
|---------|---------|---------|
| factory-warehouse-v-channel | FacLivMSP, FacBriMSP, WhNewMSP, WhBirMSP, WhLonMSP, WhExeMSP | Vertical factory→warehouse coordination |
| factories-horizontal-channel | FacLivMSP, FacBriMSP | Competitor capacity sharing |
| warehouses-horizontal-channel | WhNewMSP, WhBirMSP, WhLonMSP, WhExeMSP | Inventory pooling |
| warehouse-client-v-channel | WhNewMSP, WhBirMSP, WhLonMSP, WhExeMSP, Cli1–6MSP | Vertical warehouse→client coordination |
| clients-horizontal-channel | Cli1MSP, Cli2MSP, Cli3MSP, Cli4MSP, Cli5MSP, Cli6MSP | Joint purchasing |

---

## Chaincode — logistics-operations-cc-v2

Single unified CCaaS chaincode, sequence 2, gRPC port 9999,
deployed in `org-chaincode` namespace.

### Function Reference

| Category | Functions |
|----------|-----------|
| Vertical (factory→warehouse) | RecordProduction, InitiateShipment, ConfirmReceipt, UpdateInventory |
| Vertical (warehouse→client) | PlaceOrder, ProcessOrder, ShipToClient, ConfirmDelivery |
| Horizontal (factory) | ProposeCapacityShare, EndorseCapacityShare, ExecuteCapacityShare |
| Horizontal (warehouse) | RequestInventoryTransfer, ApproveInventoryTransfer, ExecuteInventoryTransfer |
| Horizontal (client) | ProposeJointOrder, CommitToJointOrder, NegotiatePrice, FinalizeJointOrder |
| PDC | StorePrivateCosts, StorePrivatePricing, StorePrivateBudget, QueryOwnPrivateData, QueryCompetitorPublicData, VerifyPrivacyBoundary |
| Query | QueryFactory, QueryWarehouse, QueryShipment, QueryOrder, QueryCapacityShare |

---

## Private Data Collections (12 total — one per MSP)

| Collection | MSP | Channel | Data Protected |
|------------|-----|---------|----------------|
| CostsLIV | FacLivMSP | factories-horizontal-channel | unitCost, margin |
| CostsBRI | FacBriMSP | factories-horizontal-channel | unitCost, margin |
| PricingNEW | WhNewMSP | warehouses-horizontal-channel | storageCost, markup |
| PricingBIR | WhBirMSP | warehouses-horizontal-channel | storageCost, markup |
| PricingLON | WhLonMSP | warehouses-horizontal-channel | storageCost, markup |
| PricingEXE | WhExeMSP | warehouses-horizontal-channel | storageCost, markup |
| BudgetsCLI1 | Cli1MSP | clients-horizontal-channel | maxPrice, totalBudget |
| BudgetsCLI2 | Cli2MSP | clients-horizontal-channel | maxPrice, totalBudget |
| BudgetsCLI3 | Cli3MSP | clients-horizontal-channel | maxPrice, totalBudget |
| BudgetsCLI4 | Cli4MSP | clients-horizontal-channel | maxPrice, totalBudget |
| BudgetsCLI5 | Cli5MSP | clients-horizontal-channel | maxPrice, totalBudget |
| BudgetsCLI6 | Cli6MSP | clients-horizontal-channel | maxPrice, totalBudget |

Each collection uses `requiredPeerCount=0, maxPeerCount=1` and is bound
exclusively to its owning MSP. Cross-MSP access attempts are rejected at
the Fabric gossip layer — not by chaincode logic.

---

## Key Technical Decisions

- **No `kubectl cp`** — all file transfers use `base64` encode/decode to avoid
  0-byte corruption on Windows
- **PowerShell `Set-Content @'...'@`** — all YAML configs written with
  single-quote here-strings (never EOF heredoc)
- **Channel Participation API** — `BOOTSTRAPMETHOD=none`, channels created via
  `osnadmin` (no system channel, no genesis block bootstrap)
- **CCaaS** — chaincode runs as standalone Kubernetes pod in `org-chaincode`
  namespace; peers connect via gRPC service on port 9999
- **Per-org PDC** — 12 exclusive collections, one per MSP; no tier-shared
  collections; enforcement at Fabric gossip layer
- **Static Go binary** — `CGO_ENABLED=0` for Alpine-based chaincode container
- **CoreDNS rewrites** — maps `*.example.com` TLS hostnames to K8s service names
- **`--waitForEvent`** — used on all sequential dependent invocations to prevent
  MVCC conflicts in functional tests

---

## Functional Test Results

**175 CLI operations** (121 invocations + 54 queries) across 12 test blocks.
All tests passed.

| Test | Description | Invokes | Queries | Result |
|------|-------------|---------|---------|--------|
| V1 | Vertical shipment lifecycle (6 cycles) | 36 ✅ | 12 ✅ | PASSED |
| V2 | Horizontal factory collaboration (5 cycles) | 15 ✅ | 12 ✅ | PASSED |
| V3 | Horizontal warehouse collaboration (4 cycles) | 12 ✅ | 10 ✅ | PASSED |
| V4 | Horizontal client collaboration (3 cycles) | 11 ✅ | 0 | PASSED |
| P1a | PDC own data access (12 orgs) | 8 ✅ | 6 ✅ | PASSED |
| P1b | Cross-org PDC access attempts (5) | 0 | 5 ✅ blocked | PASSED |
| P1c | Hash visibility (3 queries) | 0 | 3 ✅ | PASSED |
| G1 | Endorsement policy enforcement (12 attempts) | 12 ✅ blocked | 0 | PASSED |
| INT1 | Ledger immutability (4 attempts) | 4 ✅ blocked | 1 ✅ | PASSED |
| AV1 | Simultaneous transparency + confidentiality | 2 ✅ | 5 ✅ | PASSED |
| AV2 | Cross-channel state consistency | 3 ✅ | 4 ✅ | PASSED |
| AV3 | PDC hash as audit proof | 2 ✅ | 4 ✅ | PASSED |
| **Total** | | **105 invoke + 16 blocked** | **54 queries** | **ALL PASSED** |

Full test plan and raw CLI outputs: `tests/Tests_Plan_and_Results.docx`

---

## Caliper Benchmark Results

**3,000 transactions** across 12 rounds (3,175 total including CLI operations).

| Round | Function | PDC | Send Rate | Succ | Fail | Avg Latency |
|-------|----------|-----|-----------|------|------|-------------|
| R1 | InitiateShipment | No | 5 TPS | 40 | 160 | 1.82s |
| R2 | InitiateShipment | No | 10 TPS | 60 | 240 | 0.99s |
| R3 | InitiateShipment | No | 20 TPS | 80 | 320 | 0.58s |
| R4 | StorePrivateCosts | Yes | 5 TPS | 200 | 0 | 0.96s |
| R5 | StorePrivateCosts | Yes | 10 TPS | 300 | 0 | 0.57s |
| R6 | StorePrivateCosts variant | Yes | 10 TPS | 200 | 0 | 0.55s |
| R7 | QueryFactory | No | 20 TPS | 250 | 0 | 0.02s |
| R8 | QueryFactory | No | 40 TPS | 300 | 0 | 0.04s |
| R9 | QueryOwnPrivateData | Yes | 20 TPS | 250 | 0 | 0.03s |
| R10 | QueryOwnPrivateData | Yes | 40 TPS | 300 | 0 | 0.04s |
| R11 | ProposeCapacityShare | No | 10 TPS | 150 | 0 | 0.55s |
| R12 | StorePrivateBudget | Yes | 10 TPS | 150 | 0 | 0.54s |
| **Total** | | | | **2130** | **870** | |

> **R1–R3 MVCC note:** `InitiateShipment` performs a read-modify-write on
> shared factory state. Under concurrent submission, Fabric's optimistic
> concurrency control rejects all but one transaction per block window
> (~2s). This is correct behavior — not a failure. PDC write operations
> (R4–R6, R12) achieve 100% success because they are idempotent overwrites
> with no prior read dependency.

### PDC Performance Overhead

| Comparison | Public Avg Latency | PDC Avg Latency | Overhead |
|-----------|-------------------|-----------------|----------|
| Query at 20 TPS (R7 vs R9) | 0.02s | 0.03s | +10ms |
| Query at 40 TPS (R8 vs R10) | 0.04s | 0.04s | 0ms |
| Invoke at 10 TPS (R11 vs R5) | 0.55s | 0.57s | +20ms |

**PDC adds negligible performance overhead at all tested load levels.**

---

## Prerequisites

| Software | Version | Purpose |
|----------|---------|---------|
| Windows 10/11 | — | Host OS (16GB+ RAM, 8 CPU cores recommended) |
| Rancher Desktop | 1.20.0 | Kubernetes + Docker runtime |
| kubectl | 1.32.1 | Kubernetes CLI |
| Helm | 3.17.0 | Chart management |
| Go | 1.18+ | Chaincode development |
| Node.js | 20.10.0 | Caliper benchmark runtime |
| npm | 10.2.3 | Package manager |
| Git | 2.43.0 | Version control |

**Rancher Desktop settings:**
- Kubernetes version: `1.25.16`
- Container runtime: `dockerd (moby)`
- Memory: `16 GB`
- CPUs: `8`

---

## Quick Start

```powershell
# 1. Clone the repository
git clone https://github.com/yousrachabba/hlf-logistics-blockchain.git
cd hlf-logistics-blockchain

# 2. Follow phases in order — each phase has its own README
Get-Content phase1-environment-setup\README.md

# 3. After all phases complete, verify the cluster
kubectl get pods --all-namespaces | findstr -v "Running\|Completed"
kubectl get namespaces | findstr "org-"
```

---

## Citation

```bibtex
@article{chabba2026blockchain,
  title={Blockchain for Collaborative Logistics: Bridging Theory and
         Practice in Vertical and Horizontal Integration},
  author={Chabba, Yousra and El Oualidi, Ali and Ahlaqqach, Mustapha},
  year={2026},
  institution={ENSEM, Hassan II University, Casablanca, Morocco}
}
```

---

## Authors

**Yousra CHABBA** · **Ali EL OUALIDI** · **Mustapha AHLAQQACH**
Laboratory of Advanced Research in Industrial & Logistic Engineering (LARILE)
ENSEM, Hassan II University, Casablanca, Morocco
✉ yousra.chabba@ensem.ac.ma

---

## License

Apache License 2.0 — see [LICENSE](LICENSE%20APACHE%202.0.md)
