# Crypto Config V2 — Directory Structure

## Overview

This directory documents the expected MSP directory layout for the v2
network. Private keys and certificates are NOT included in this repository.

The full crypto material was generated during Phase 5 using fabric-ca-client
against the 14 CAs deployed in Phase 4, and lives at:
C:\HLF-Logistics\crypto-config-v2\ on the deployment machine.

## Why No Certs in This Repo

Private keys must never be committed to version control.
Certificate files (.pem) are also excluded since they are machine-specific
and must be regenerated for each deployment using the CA server configs
provided in phase4 and phase5.

## Expected Directory Layout

The file structure.md in this directory contains the full directory tree
extracted from the live deployment (directories and non-key files only).

For each organization the layout follows this pattern:
crypto-config-v2/
+-- ordererOrganizations/
|   +-- orderer.example.com/
|       +-- ca/
|       +-- msp/
|       +-- orderers/
|       |   +-- orderer0/
|       |       +-- msp/
|       |       +-- tls/
|       +-- tlsca/
|       +-- users/
+-- peerOrganizations/
+-- facliv.example.com/         # FacLivMSP
|   +-- ca/
|   +-- msp/
|   +-- peers/
|   |   +-- peer0/
|   |       +-- msp/
|   |       +-- tls/
|   +-- tlsca/
|   +-- users/
|       +-- Admin@facliv.example.com/
|           +-- msp/
+-- facbri.example.com/         # FacBriMSP
+-- whnew.example.com/          # WhNewMSP
+-- whbir.example.com/          # WhBirMSP
+-- whlon.example.com/          # WhLonMSP
+-- whexe.example.com/          # WhExeMSP
+-- cli1.example.com/           # Cli1MSP
+-- cli2.example.com/           # Cli2MSP
+-- cli3.example.com/           # Cli3MSP
+-- cli4.example.com/           # Cli4MSP
+-- cli5.example.com/           # Cli5MSP
+-- cli6.example.com/           # Cli6MSP

## Reproducing the Crypto Material

Follow Phase 5 instructions to re-enroll identities against the CAs
deployed in Phase 4. Each org enrolls against its own CA exclusively.

## Secrets in Kubernetes

Crypto material is pushed to Kubernetes as secrets using base64 encoding.
Never use kubectl cp for cert/key transfer — it causes 0-byte corruption
on Windows. Use:

```powershell
$cert = [Convert]::ToBase64String([IO.File]::ReadAllBytes("path\to\cert.pem"))
kubectl create secret generic secret-name --from-literal=cert.pem=$cert -n namespace
```
