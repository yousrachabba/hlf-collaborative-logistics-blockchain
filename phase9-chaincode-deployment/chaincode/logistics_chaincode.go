package main

import (
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "log"
    "time"

    "github.com/hyperledger/fabric-chaincode-go/pkg/cid"
    "github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type LogisticsContract struct {
    contractapi.Contract
}

// ============================================================
// STRUCTS
// ============================================================

type Factory struct {
    FactoryID         string  `json:"factoryID"`
    Location          string  `json:"location"`
    ProductID         string  `json:"productID"`
    AvailableCapacity float64 `json:"availableCapacity"`
    AllocatedCapacity float64 `json:"allocatedCapacity"`
    DemandForecast    float64 `json:"demandForecast"`
    UpdatedAt         string  `json:"updatedAt"`
}

type Warehouse struct {
    WarehouseID  string  `json:"warehouseID"`
    Location     string  `json:"location"`
    ProductID    string  `json:"productID"`
    CurrentStock float64 `json:"currentStock"`
    ReorderPoint float64 `json:"reorderPoint"`
    MaxCapacity  float64 `json:"maxCapacity"`
    UpdatedAt    string  `json:"updatedAt"`
}

type Client struct {
    ClientID     string `json:"clientID"`
    Name         string `json:"name"`
    Location     string `json:"location"`
    ActiveOrders int    `json:"activeOrders"`
    UpdatedAt    string `json:"updatedAt"`
}

type Shipment struct {
    ShipmentID      string   `json:"shipmentID"`
    OriginID        string   `json:"originID"`
    OriginType      string   `json:"originType"`
    DestinationID   string   `json:"destinationID"`
    DestinationType string   `json:"destinationType"`
    ProductID       string   `json:"productID"`
    Quantity        float64  `json:"quantity"`
    Status          string   `json:"status"`
    InitiatedAt     string   `json:"initiatedAt"`
    DeliveredAt     string   `json:"deliveredAt,omitempty"`
    ConfirmedAt     string   `json:"confirmedAt,omitempty"`
    Endorsers       []string `json:"endorsers"`
}

type Order struct {
    OrderID     string  `json:"orderID"`
    ClientID    string  `json:"clientID"`
    WarehouseID string  `json:"warehouseID"`
    ProductID   string  `json:"productID"`
    Quantity    float64 `json:"quantity"`
    Status      string  `json:"status"`
    PlacedAt    string  `json:"placedAt"`
    ProcessedAt string  `json:"processedAt,omitempty"`
    ShippedAt   string  `json:"shippedAt,omitempty"`
    DeliveredAt string  `json:"deliveredAt,omitempty"`
    ConfirmedAt string  `json:"confirmedAt,omitempty"`
}

type CapacityShare struct {
    ShareID          string  `json:"shareID"`
    ProposingFactory string  `json:"proposingFactory"`
    TargetFactory    string  `json:"targetFactory"`
    ProductID        string  `json:"productID"`
    Quantity         float64 `json:"quantity"`
    Endorsed         bool    `json:"endorsed"`
    Executed         bool    `json:"executed"`
    CreatedAt        string  `json:"createdAt"`
}

type InventoryTransfer struct {
    TransferID          string  `json:"transferID"`
    RequestingWarehouse string  `json:"requestingWarehouse"`
    SourceWarehouse     string  `json:"sourceWarehouse"`
    ProductID           string  `json:"productID"`
    Quantity            float64 `json:"quantity"`
    Approved            bool    `json:"approved"`
    Executed            bool    `json:"executed"`
    CreatedAt           string  `json:"createdAt"`
}

type JointOrder struct {
    OrderID              string             `json:"orderID"`
    InitiatingClient     string             `json:"initiatingClient"`
    ParticipatingClients []string           `json:"participatingClients"`
    ClientCommitments    map[string]float64 `json:"clientCommitments"`
    ProductID            string             `json:"productID"`
    TotalQuantity        float64            `json:"totalQuantity"`
    ProposedPrice        float64            `json:"proposedPrice"`
    FinalPrice           float64            `json:"finalPrice"`
    Finalized            bool               `json:"finalized"`
    CreatedAt            string             `json:"createdAt"`
}

type FactoryPrivateCosts struct {
    FactoryID string  `json:"factoryID"`
    UnitCost  float64 `json:"unitCost"`
    Margin    float64 `json:"margin"`
}

type WarehousePrivatePricing struct {
    WarehouseID string  `json:"warehouseID"`
    StorageCost float64 `json:"storageCost"`
    Markup      float64 `json:"markup"`
}

type ClientPrivateBudget struct {
    ClientID        string  `json:"clientID"`
    MaxPricePerUnit float64 `json:"maxPricePerUnit"`
    TotalBudget     float64 `json:"totalBudget"`
}

// ============================================================
// KEY PREFIXES
// ============================================================

const (
    FACTORY_PREFIX            = "FACTORY_"
    WAREHOUSE_PREFIX          = "WAREHOUSE_"
    CLIENT_PREFIX             = "CLIENT_"
    SHIPMENT_PREFIX           = "SHIPMENT_"
    ORDER_PREFIX              = "ORDER_"
    CAPACITY_SHARE_PREFIX     = "CAPSHARE_"
    INVENTORY_TRANSFER_PREFIX = "INVTRANSFER_"
    JOINT_ORDER_PREFIX        = "JOINTORDER_"
    COSTS_HASH_PREFIX         = "COSTSHASH_"
    PRICING_HASH_PREFIX       = "PRICINGHASH_"
    BUDGET_HASH_PREFIX        = "BUDGETHASH_"
)

// ============================================================
// PDC COLLECTION NAMES ? one per entity (reviewer fix)
// ============================================================

const (
    COLLECTION_COSTS_LIV   = "CostsLIV"
    COLLECTION_COSTS_BRI   = "CostsBRI"
    COLLECTION_PRICING_NEW = "PricingNEW"
    COLLECTION_PRICING_BIR = "PricingBIR"
    COLLECTION_PRICING_LON = "PricingLON"
    COLLECTION_PRICING_EXE = "PricingEXE"
    COLLECTION_BUDGET_CLI1 = "BudgetsCLI1"
    COLLECTION_BUDGET_CLI2 = "BudgetsCLI2"
    COLLECTION_BUDGET_CLI3 = "BudgetsCLI3"
    COLLECTION_BUDGET_CLI4 = "BudgetsCLI4"
    COLLECTION_BUDGET_CLI5 = "BudgetsCLI5"
    COLLECTION_BUDGET_CLI6 = "BudgetsCLI6"
)

// ============================================================
// MSP IDENTITY HELPERS ? replaces exact-string MSP checks
// ============================================================

func isFactory(mspID string) bool {
    return mspID == "FacLivMSP" || mspID == "FacBriMSP"
}

func isWarehouse(mspID string) bool {
    return mspID == "WhNewMSP" || mspID == "WhBirMSP" ||
        mspID == "WhLonMSP" || mspID == "WhExeMSP"
}

func isClient(mspID string) bool {
    for i := 1; i <= 6; i++ {
        if mspID == fmt.Sprintf("Cli%dMSP", i) {
            return true
        }
    }
    return false
}

// getFactoryCollection returns the PDC collection name for a given factory MSP.
func getFactoryCollection(mspID string) (string, error) {
    switch mspID {
    case "FacLivMSP":
        return COLLECTION_COSTS_LIV, nil
    case "FacBriMSP":
        return COLLECTION_COSTS_BRI, nil
    }
    return "", fmt.Errorf("no PDC collection mapped for MSP %s", mspID)
}

// getWarehouseCollection returns the PDC collection name for a given warehouse MSP.
func getWarehouseCollection(mspID string) (string, error) {
    switch mspID {
    case "WhNewMSP":
        return COLLECTION_PRICING_NEW, nil
    case "WhBirMSP":
        return COLLECTION_PRICING_BIR, nil
    case "WhLonMSP":
        return COLLECTION_PRICING_LON, nil
    case "WhExeMSP":
        return COLLECTION_PRICING_EXE, nil
    }
    return "", fmt.Errorf("no PDC collection mapped for MSP %s", mspID)
}

// getClientCollection returns the PDC collection name for a given client MSP.
func getClientCollection(mspID string) (string, error) {
    switch mspID {
    case "Cli1MSP":
        return COLLECTION_BUDGET_CLI1, nil
    case "Cli2MSP":
        return COLLECTION_BUDGET_CLI2, nil
    case "Cli3MSP":
        return COLLECTION_BUDGET_CLI3, nil
    case "Cli4MSP":
        return COLLECTION_BUDGET_CLI4, nil
    case "Cli5MSP":
        return COLLECTION_BUDGET_CLI5, nil
    case "Cli6MSP":
        return COLLECTION_BUDGET_CLI6, nil
    }
    return "", fmt.Errorf("no PDC collection mapped for MSP %s", mspID)
}

// ============================================================
// UTILITY
// ============================================================

func timestamp() string {
    return time.Now().UTC().Format(time.RFC3339)
}

func hashJSON(data interface{}) (string, error) {
    b, err := json.Marshal(data)
    if err != nil {
        return "", err
    }
    h := sha256.Sum256(b)
    return fmt.Sprintf("%x", h), nil
}

func getCallerMSP(ctx contractapi.TransactionContextInterface) (string, error) {
    mspID, err := cid.GetMSPID(ctx.GetStub())
    if err != nil {
        return "", fmt.Errorf("failed to get caller MSP: %v", err)
    }
    return mspID, nil
}

// ============================================================
// InitLedger ? seeds public ledger; each org writes only its own PDC
// ============================================================

func (lc *LogisticsContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
    callerMSP, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }

    // --- Public data: written by any org on first call ---
    factories := []Factory{
        {FactoryID: "FAC-LIV", Location: "Liverpool", ProductID: "PROD-001", AvailableCapacity: 3500, AllocatedCapacity: 0, DemandForecast: 3200, UpdatedAt: timestamp()},
        {FactoryID: "FAC-BRI", Location: "Brighton", ProductID: "PROD-001", AvailableCapacity: 4200, AllocatedCapacity: 0, DemandForecast: 3900, UpdatedAt: timestamp()},
    }
    for _, f := range factories {
        data, _ := json.Marshal(f)
        if err := ctx.GetStub().PutState(FACTORY_PREFIX+f.FactoryID, data); err != nil {
            return fmt.Errorf("failed to put factory %s: %v", f.FactoryID, err)
        }
    }

    warehouses := []Warehouse{
        {WarehouseID: "WH-NEW", Location: "Newcastle", ProductID: "PROD-001", CurrentStock: 1200, ReorderPoint: 300, MaxCapacity: 3000, UpdatedAt: timestamp()},
        {WarehouseID: "WH-BIR", Location: "Birmingham", ProductID: "PROD-001", CurrentStock: 1500, ReorderPoint: 400, MaxCapacity: 4000, UpdatedAt: timestamp()},
        {WarehouseID: "WH-LON", Location: "London", ProductID: "PROD-001", CurrentStock: 2000, ReorderPoint: 500, MaxCapacity: 5000, UpdatedAt: timestamp()},
        {WarehouseID: "WH-EXE", Location: "Exeter", ProductID: "PROD-001", CurrentStock: 800, ReorderPoint: 200, MaxCapacity: 2000, UpdatedAt: timestamp()},
    }
    for _, w := range warehouses {
        data, _ := json.Marshal(w)
        if err := ctx.GetStub().PutState(WAREHOUSE_PREFIX+w.WarehouseID, data); err != nil {
            return fmt.Errorf("failed to put warehouse %s: %v", w.WarehouseID, err)
        }
    }

    clients := []Client{
        {ClientID: "CLI-1", Name: "RetailCo North", Location: "Manchester", ActiveOrders: 0, UpdatedAt: timestamp()},
        {ClientID: "CLI-2", Name: "RetailCo South", Location: "London", ActiveOrders: 0, UpdatedAt: timestamp()},
        {ClientID: "CLI-3", Name: "MegaStore East", Location: "Norwich", ActiveOrders: 0, UpdatedAt: timestamp()},
        {ClientID: "CLI-4", Name: "MegaStore West", Location: "Bristol", ActiveOrders: 0, UpdatedAt: timestamp()},
        {ClientID: "CLI-5", Name: "QuickShop A", Location: "Leeds", ActiveOrders: 0, UpdatedAt: timestamp()},
        {ClientID: "CLI-6", Name: "QuickShop B", Location: "Sheffield", ActiveOrders: 0, UpdatedAt: timestamp()},
    }
    for _, c := range clients {
        data, _ := json.Marshal(c)
        if err := ctx.GetStub().PutState(CLIENT_PREFIX+c.ClientID, data); err != nil {
            return fmt.Errorf("failed to put client %s: %v", c.ClientID, err)
        }
    }

    // --- Private data: each org writes ONLY its own collection ---
    if callerMSP == "FacLivMSP" {
        fc := FactoryPrivateCosts{FactoryID: "FAC-LIV", UnitCost: 52.30, Margin: 18}
        data, _ := json.Marshal(fc)
        if err := ctx.GetStub().PutPrivateData(COLLECTION_COSTS_LIV, "COSTS_FAC-LIV", data); err != nil {
            return fmt.Errorf("FacLivMSP failed to write CostsLIV: %v", err)
        }
        h, _ := hashJSON(fc)
        ctx.GetStub().PutState(COSTS_HASH_PREFIX+"FAC-LIV", []byte(h))
    }

    if callerMSP == "FacBriMSP" {
        fc := FactoryPrivateCosts{FactoryID: "FAC-BRI", UnitCost: 48.50, Margin: 21}
        data, _ := json.Marshal(fc)
        if err := ctx.GetStub().PutPrivateData(COLLECTION_COSTS_BRI, "COSTS_FAC-BRI", data); err != nil {
            return fmt.Errorf("FacBriMSP failed to write CostsBRI: %v", err)
        }
        h, _ := hashJSON(fc)
        ctx.GetStub().PutState(COSTS_HASH_PREFIX+"FAC-BRI", []byte(h))
    }

    warehousePricingMap := map[string]WarehousePrivatePricing{
        "WhNewMSP": {WarehouseID: "WH-NEW", StorageCost: 5.00, Markup: 15},
        "WhBirMSP": {WarehouseID: "WH-BIR", StorageCost: 5.00, Markup: 15},
        "WhLonMSP": {WarehouseID: "WH-LON", StorageCost: 5.00, Markup: 15},
        "WhExeMSP": {WarehouseID: "WH-EXE", StorageCost: 5.00, Markup: 15},
    }
    if wp, ok := warehousePricingMap[callerMSP]; ok {
        col, err := getWarehouseCollection(callerMSP)
        if err != nil {
            return err
        }
        data, _ := json.Marshal(wp)
        if err := ctx.GetStub().PutPrivateData(col, "PRICING_"+wp.WarehouseID, data); err != nil {
            return fmt.Errorf("%s failed to write %s: %v", callerMSP, col, err)
        }
        h, _ := hashJSON(wp)
        ctx.GetStub().PutState(PRICING_HASH_PREFIX+wp.WarehouseID, []byte(h))
    }

    clientBudgetMap := map[string]ClientPrivateBudget{
        "Cli1MSP": {ClientID: "CLI-1", MaxPricePerUnit: 80.00, TotalBudget: 50000.00},
        "Cli2MSP": {ClientID: "CLI-2", MaxPricePerUnit: 80.00, TotalBudget: 50000.00},
        "Cli3MSP": {ClientID: "CLI-3", MaxPricePerUnit: 80.00, TotalBudget: 50000.00},
        "Cli4MSP": {ClientID: "CLI-4", MaxPricePerUnit: 80.00, TotalBudget: 50000.00},
        "Cli5MSP": {ClientID: "CLI-5", MaxPricePerUnit: 80.00, TotalBudget: 50000.00},
        "Cli6MSP": {ClientID: "CLI-6", MaxPricePerUnit: 80.00, TotalBudget: 50000.00},
    }
    if cb, ok := clientBudgetMap[callerMSP]; ok {
        col, err := getClientCollection(callerMSP)
        if err != nil {
            return err
        }
        data, _ := json.Marshal(cb)
        if err := ctx.GetStub().PutPrivateData(col, "BUDGET_"+cb.ClientID, data); err != nil {
            return fmt.Errorf("%s failed to write %s: %v", callerMSP, col, err)
        }
        h, _ := hashJSON(cb)
        ctx.GetStub().PutState(BUDGET_HASH_PREFIX+cb.ClientID, []byte(h))
    }

    log.Printf("InitLedger completed by %s", callerMSP)
    return nil
}

func main() {
    chaincode, err := contractapi.NewChaincode(&LogisticsContract{})
    if err != nil {
        log.Panicf("Error creating logistics chaincode: %v", err)
    }
    if err := chaincode.Start(); err != nil {
        log.Panicf("Error starting logistics chaincode: %v", err)
    }
}
