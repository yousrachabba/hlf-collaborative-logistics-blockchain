# Caliper Benchmark

## Overview

12-round performance benchmark using Hyperledger Caliper 0.6.0.
Tests invoke and query operations across public state and Private Data
Collections (PDC) at varying load levels.

## Files

| File | Purpose |
|------|---------|
| benchconfig-v2.yaml | Benchmark configuration (12 rounds, TPS rates, workers) |
| network-config-v2.yaml | Caliper network config (peers, orderer, channels, MSPs) |
| connection-facliv.yaml | Connection profile for FacLivMSP peer |
| connection-whnew.yaml | Connection profile for WhNewMSP peer |
| connection-cli1.yaml | Connection profile for Cli1MSP peer |
| workloads/r1-initiate-shipment.js | R1: InitiateShipment at 5 TPS |
| workloads/r2-initiate-shipment-med.js | R2: InitiateShipment at 10 TPS |
| workloads/r3-initiate-shipment-high.js | R3: InitiateShipment at 20 TPS |
| workloads/r4-store-private-costs-low.js | R4: StorePrivateCosts (PDC) at 5 TPS |
| workloads/r5-store-private-costs-med.js | R5: StorePrivateCosts (PDC) at 10 TPS |
| workloads/r6-store-private-pricing.js | R6: StorePrivateCosts variant (PDC) at 10 TPS |
| workloads/r7-query-factory.js | R7: QueryFactory at 20 TPS |
| workloads/r8-query-factory-high.js | R8: QueryFactory at 40 TPS |
| workloads/r9-query-own-private-data.js | R9: QueryOwnPrivateData (PDC) at 20 TPS |
| workloads/r10-query-own-private-data-high.js | R10: QueryOwnPrivateData (PDC) at 40 TPS |
| workloads/r11-propose-joint-order.js | R11: ProposeCapacityShare at 10 TPS |
| workloads/r12-store-private-budget.js | R12: StorePrivateBudget (PDC) at 10 TPS |

## Prerequisites

```powershell
# Install Caliper CLI in the caliper workspace
cd C:\caliper-workspace
npm install --save-dev @hyperledger/caliper-cli@0.6.0
npm install --save-dev @hyperledger/caliper-fabric@0.6.0
```

Node.js 20.10.0 and npm 10.2.3 required.

## Prerequisites — Port Forwards

All port-forwards must be active before running the benchmark.
Open 4 separate PowerShell terminals:

```powershell
# Terminal 1
kubectl port-forward svc/orderer0-orderer-example-com 7050:7050 -n org-orderer

# Terminal 2
kubectl port-forward svc/facliv-peer0 7061:7051 -n org-fac-liv

# Terminal 3
kubectl port-forward svc/whnew-peer0 7062:7051 -n org-wh-new

# Terminal 4
kubectl port-forward svc/cli1-peer0 7063:7051 -n org-cli-1
```

## Running the Benchmark

```powershell
cd C:\caliper-workspace
npx caliper launch manager `
    --caliper-workspace C:\caliper-workspace `
    --caliper-networkconfig network-config-v2.yaml `
    --caliper-benchconfig benchconfig-v2.yaml
```

Expected result: 12 rounds complete, report.html generated in workspace.

## Benchmark Results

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

Total: 2130 successful / 870 MVCC conflicts (R1-R3 only) / 3000 sent

## MVCC Explanation

R1-R3 (InitiateShipment) show MVCC_READ_CONFLICT failures because
InitiateShipment performs a read-modify-write on the factory state key.
Under concurrent submission from 2 workers, all but one transaction per
block window (~2s) are rejected by Fabric optimistic concurrency control.
This is correct behavior — not a system failure.

R4-R12 achieve 100% success because StorePrivateCosts, QueryFactory,
and QueryOwnPrivateData are either idempotent overwrites or read-only
operations with no MVCC sensitivity.

## PDC Overhead Summary

| Comparison | Public | PDC | Overhead |
|-----------|--------|-----|----------|
| Query 20 TPS (R7 vs R9) | 0.02s | 0.03s | +10ms |
| Query 40 TPS (R8 vs R10) | 0.04s | 0.04s | 0ms |
| Invoke 10 TPS (R11 vs R5) | 0.55s | 0.57s | +20ms |

PDC adds negligible overhead at all tested load levels.
