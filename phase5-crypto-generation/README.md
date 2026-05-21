# Phase 5 — Crypto Material Generation

## Objective

Generate all cryptographic identities (admin, peer, orderer, CA certs) for
each of the 12 organizations plus the orderer. Each organization enrolls
against its own CA deployed in Phase 4.

## Files in This Phase

| File | Purpose |
|------|---------|
| configtx.yaml | Channel profiles and MSP definitions for all 5 channels |
| fabric-ca-server-config-facliv.yaml | CA server config reference (FacLivMSP) |
| core-facliv.yaml | Peer core config reference (FacLivMSP) |

## Step 1 — Enroll CA admin for each org

Repeat for each organization, substituting org-specific values.
Example for FacLivMSP:

```powershell
# Set env vars for fabric-ca-client
$env:FABRIC_CA_CLIENT_HOME = "C:\HLF-Logistics\crypto-config-v2\facliv.example.com"
fabric-ca-client enroll -u https://admin:<CA_PASSWORD>@peer0.facliv.example.com:7054 --caname fabric-ca-fac-liv --tls.certfiles tls-root-cert.pem
```

## Step 2 — Register peer identity

```powershell
fabric-ca-client register --caname fabric-ca-fac-liv `
  --id.name peer0 --id.secret peer0pw --id.type peer `
  --tls.certfiles tls-root-cert.pem
```

## Step 3 — Register org admin identity

```powershell
fabric-ca-client register --caname fabric-ca-fac-liv `
  --id.name facliv-admin --id.secret adminpw --id.type admin `
  --tls.certfiles tls-root-cert.pem
```

## Step 4 — Enroll peer and admin identities

```powershell
fabric-ca-client enroll -u https://peer0:peer0pw@peer0.facliv.example.com:7054 `
  --caname fabric-ca-fac-liv -M peer0/msp `
  --tls.certfiles tls-root-cert.pem
```

## Step 5 — Generate channel artifacts with configtxgen

The configtx.yaml defines all 5 channel profiles:
- FactoryWarehouseVChannel
- FactoriesHorizontalChannel
- WarehousesHorizontalChannel
- WarehouseClientVChannel
- ClientsHorizontalChannel

```powershell
configtxgen -profile FactoryWarehouseVChannel `
  -outputCreateChannelTx factory-warehouse-v-channel.tx `
  -channelID factory-warehouse-v-channel `
  -configPath .
```

Repeat for each of the 5 channels.

## Crypto Directory Structure

See `../crypto-config-v2-structure/structure.md` for the full MSP
directory layout. Private keys are never committed to this repository.

## Important Notes

- All crypto material lives at C:\HLF-Logistics\crypto-config-v2\ on the
  deployment machine — not included in this repo (private keys excluded)
- The structure.md file shows the expected directory layout for reproduction
- fabric-ca-client must be run from a pod or from the host with TLS certs
  accessible — we used kubectl exec into fabric-tools pods in org-admin
- Secrets are pushed to Kubernetes via base64 encoding (never kubectl cp)

## Next Phase

Proceed to [Phase 6 — Peer Deployment](../phase6-peer-deployment/README.md)
