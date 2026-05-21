package main

import (
    "encoding/json"
    "fmt"
    "time"

    "github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// ============================================================
// VERTICAL: FACTORY -> WAREHOUSE
// ============================================================

func (lc *LogisticsContract) RecordProduction(ctx contractapi.TransactionContextInterface, factoryID string, quantity float64, productID string) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isFactory(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a factory MSP can record production (caller: %s)", mspID)
    }
    data, err := ctx.GetStub().GetState(FACTORY_PREFIX + factoryID)
    if err != nil || data == nil {
        return fmt.Errorf("factory %s does not exist", factoryID)
    }
    var factory Factory
    if err := json.Unmarshal(data, &factory); err != nil {
        return err
    }
    factory.AvailableCapacity += quantity
    factory.ProductID = productID
    factory.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
    updated, _ := json.Marshal(factory)
    return ctx.GetStub().PutState(FACTORY_PREFIX+factoryID, updated)
}

func (lc *LogisticsContract) InitiateShipment(ctx contractapi.TransactionContextInterface, shipmentID string, factoryID string, warehouseID string, quantity float64) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isFactory(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a factory MSP can initiate shipments (caller: %s)", mspID)
    }
    factoryData, err := ctx.GetStub().GetState(FACTORY_PREFIX + factoryID)
    if err != nil || factoryData == nil {
        return fmt.Errorf("factory %s does not exist", factoryID)
    }
    var factory Factory
    if err := json.Unmarshal(factoryData, &factory); err != nil {
        return err
    }
    if factory.AvailableCapacity < quantity {
        return fmt.Errorf("insufficient capacity: available=%.2f requested=%.2f", factory.AvailableCapacity, quantity)
    }
    whData, err := ctx.GetStub().GetState(WAREHOUSE_PREFIX + warehouseID)
    if err != nil || whData == nil {
        return fmt.Errorf("warehouse %s does not exist", warehouseID)
    }
    existing, err := ctx.GetStub().GetState(SHIPMENT_PREFIX + shipmentID)
    if err != nil {
        return err
    }
    if existing != nil {
        return fmt.Errorf("shipment %s already exists", shipmentID)
    }
    shipment := Shipment{
        ShipmentID:      shipmentID,
        OriginID:        factoryID,
        OriginType:      "factory",
        DestinationID:   warehouseID,
        DestinationType: "warehouse",
        ProductID:       factory.ProductID,
        Quantity:        quantity,
        Status:          "initiated",
        InitiatedAt:     time.Now().UTC().Format(time.RFC3339),
        Endorsers:       []string{mspID, "warehouse"},
    }
    factory.AvailableCapacity -= quantity
    factory.AllocatedCapacity += quantity
    factory.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
    updatedFactory, _ := json.Marshal(factory)
    if err := ctx.GetStub().PutState(FACTORY_PREFIX+factoryID, updatedFactory); err != nil {
        return err
    }
    data, _ := json.Marshal(shipment)
    return ctx.GetStub().PutState(SHIPMENT_PREFIX+shipmentID, data)
}

func (lc *LogisticsContract) ConfirmReceipt(ctx contractapi.TransactionContextInterface, shipmentID string, warehouseID string) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isWarehouse(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a warehouse MSP can confirm receipt (caller: %s)", mspID)
    }
    shipData, err := ctx.GetStub().GetState(SHIPMENT_PREFIX + shipmentID)
    if err != nil || shipData == nil {
        return fmt.Errorf("shipment %s does not exist", shipmentID)
    }
    var shipment Shipment
    if err := json.Unmarshal(shipData, &shipment); err != nil {
        return err
    }
    if shipment.Status != "initiated" {
        return fmt.Errorf("shipment %s is not in initiated state (current: %s)", shipmentID, shipment.Status)
    }
    if shipment.DestinationID != warehouseID {
        return fmt.Errorf("shipment %s destination is %s not %s", shipmentID, shipment.DestinationID, warehouseID)
    }
    whData, err := ctx.GetStub().GetState(WAREHOUSE_PREFIX + warehouseID)
    if err != nil || whData == nil {
        return fmt.Errorf("warehouse %s does not exist", warehouseID)
    }
    var warehouse Warehouse
    if err := json.Unmarshal(whData, &warehouse); err != nil {
        return err
    }
    warehouse.CurrentStock += shipment.Quantity
    warehouse.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
    updatedWH, _ := json.Marshal(warehouse)
    if err := ctx.GetStub().PutState(WAREHOUSE_PREFIX+warehouseID, updatedWH); err != nil {
        return err
    }
    shipment.Status = "received"
    shipment.ConfirmedAt = time.Now().UTC().Format(time.RFC3339)
    updated, _ := json.Marshal(shipment)
    return ctx.GetStub().PutState(SHIPMENT_PREFIX+shipmentID, updated)
}

func (lc *LogisticsContract) UpdateInventory(ctx contractapi.TransactionContextInterface, warehouseID string, newStock float64) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isWarehouse(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a warehouse MSP can update inventory (caller: %s)", mspID)
    }
    whData, err := ctx.GetStub().GetState(WAREHOUSE_PREFIX + warehouseID)
    if err != nil || whData == nil {
        return fmt.Errorf("warehouse %s does not exist", warehouseID)
    }
    var warehouse Warehouse
    if err := json.Unmarshal(whData, &warehouse); err != nil {
        return err
    }
    warehouse.CurrentStock = newStock
    warehouse.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
    updated, _ := json.Marshal(warehouse)
    return ctx.GetStub().PutState(WAREHOUSE_PREFIX+warehouseID, updated)
}

// ============================================================
// VERTICAL: WAREHOUSE -> CLIENT
// ============================================================

func (lc *LogisticsContract) PlaceOrder(ctx contractapi.TransactionContextInterface, orderID string, clientID string, warehouseID string, quantity float64) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isClient(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a client MSP can place orders (caller: %s)", mspID)
    }
    clientData, err := ctx.GetStub().GetState(CLIENT_PREFIX + clientID)
    if err != nil || clientData == nil {
        return fmt.Errorf("client %s does not exist", clientID)
    }
    whData, err := ctx.GetStub().GetState(WAREHOUSE_PREFIX + warehouseID)
    if err != nil || whData == nil {
        return fmt.Errorf("warehouse %s does not exist", warehouseID)
    }
    var warehouse Warehouse
    if err := json.Unmarshal(whData, &warehouse); err != nil {
        return err
    }
    existing, err := ctx.GetStub().GetState(ORDER_PREFIX + orderID)
    if err != nil {
        return err
    }
    if existing != nil {
        return fmt.Errorf("order %s already exists", orderID)
    }
    order := Order{
        OrderID:     orderID,
        ClientID:    clientID,
        WarehouseID: warehouseID,
        ProductID:   warehouse.ProductID,
        Quantity:    quantity,
        Status:      "placed",
        PlacedAt:    time.Now().UTC().Format(time.RFC3339),
    }
    var client Client
    json.Unmarshal(clientData, &client)
    client.ActiveOrders++
    client.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
    updatedClient, _ := json.Marshal(client)
    if err := ctx.GetStub().PutState(CLIENT_PREFIX+clientID, updatedClient); err != nil {
        return err
    }
    data, _ := json.Marshal(order)
    return ctx.GetStub().PutState(ORDER_PREFIX+orderID, data)
}

func (lc *LogisticsContract) ProcessOrder(ctx contractapi.TransactionContextInterface, orderID string, warehouseID string) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isWarehouse(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a warehouse MSP can process orders (caller: %s)", mspID)
    }
    orderData, err := ctx.GetStub().GetState(ORDER_PREFIX + orderID)
    if err != nil || orderData == nil {
        return fmt.Errorf("order %s does not exist", orderID)
    }
    var order Order
    if err := json.Unmarshal(orderData, &order); err != nil {
        return err
    }
    if order.WarehouseID != warehouseID {
        return fmt.Errorf("order %s belongs to warehouse %s not %s", orderID, order.WarehouseID, warehouseID)
    }
    if order.Status != "placed" {
        return fmt.Errorf("order %s must be placed before processing (current: %s)", orderID, order.Status)
    }
    whData, err := ctx.GetStub().GetState(WAREHOUSE_PREFIX + warehouseID)
    if err != nil || whData == nil {
        return fmt.Errorf("warehouse %s does not exist", warehouseID)
    }
    var warehouse Warehouse
    if err := json.Unmarshal(whData, &warehouse); err != nil {
        return err
    }
    if warehouse.CurrentStock < order.Quantity {
        return fmt.Errorf("insufficient stock: available=%.2f requested=%.2f", warehouse.CurrentStock, order.Quantity)
    }
    warehouse.CurrentStock -= order.Quantity
    warehouse.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
    updatedWH, _ := json.Marshal(warehouse)
    if err := ctx.GetStub().PutState(WAREHOUSE_PREFIX+warehouseID, updatedWH); err != nil {
        return err
    }
    order.Status = "processed"
    order.ProcessedAt = time.Now().UTC().Format(time.RFC3339)
    updated, _ := json.Marshal(order)
    return ctx.GetStub().PutState(ORDER_PREFIX+orderID, updated)
}

func (lc *LogisticsContract) ShipToClient(ctx contractapi.TransactionContextInterface, orderID string, warehouseID string) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isWarehouse(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a warehouse MSP can ship to client (caller: %s)", mspID)
    }
    orderData, err := ctx.GetStub().GetState(ORDER_PREFIX + orderID)
    if err != nil || orderData == nil {
        return fmt.Errorf("order %s does not exist", orderID)
    }
    var order Order
    if err := json.Unmarshal(orderData, &order); err != nil {
        return err
    }
    if order.Status != "processed" {
        return fmt.Errorf("order %s must be processed before shipping (current: %s)", orderID, order.Status)
    }
    order.Status = "shipped"
    order.ShippedAt = time.Now().UTC().Format(time.RFC3339)
    updated, _ := json.Marshal(order)
    return ctx.GetStub().PutState(ORDER_PREFIX+orderID, updated)
}

func (lc *LogisticsContract) ConfirmDelivery(ctx contractapi.TransactionContextInterface, orderID string, clientID string) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isClient(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a client MSP can confirm delivery (caller: %s)", mspID)
    }
    orderData, err := ctx.GetStub().GetState(ORDER_PREFIX + orderID)
    if err != nil || orderData == nil {
        return fmt.Errorf("order %s does not exist", orderID)
    }
    var order Order
    if err := json.Unmarshal(orderData, &order); err != nil {
        return err
    }
    if order.ClientID != clientID {
        return fmt.Errorf("ACCESS_DENIED: order %s belongs to client %s", orderID, order.ClientID)
    }
    if order.Status != "shipped" {
        return fmt.Errorf("order %s must be shipped before confirming delivery (current: %s)", orderID, order.Status)
    }
    order.Status = "delivered"
    order.DeliveredAt = time.Now().UTC().Format(time.RFC3339)
    order.ConfirmedAt = time.Now().UTC().Format(time.RFC3339)
    updated, _ := json.Marshal(order)
    if err := ctx.GetStub().PutState(ORDER_PREFIX+orderID, updated); err != nil {
        return err
    }
    clientData, err := ctx.GetStub().GetState(CLIENT_PREFIX + clientID)
    if err != nil || clientData == nil {
        return fmt.Errorf("client %s does not exist", clientID)
    }
    var client Client
    json.Unmarshal(clientData, &client)
    if client.ActiveOrders > 0 {
        client.ActiveOrders--
    }
    client.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
    updatedClient, _ := json.Marshal(client)
    return ctx.GetStub().PutState(CLIENT_PREFIX+clientID, updatedClient)
}

// ============================================================
// HORIZONTAL: FACTORY <-> FACTORY
// ============================================================

func (lc *LogisticsContract) ProposeCapacityShare(ctx contractapi.TransactionContextInterface, shareID string, proposingFactory string, targetFactory string, quantity float64) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isFactory(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a factory MSP can propose capacity shares (caller: %s)", mspID)
    }
    if proposingFactory == targetFactory {
        return fmt.Errorf("proposing and target factory must be different")
    }
    propData, err := ctx.GetStub().GetState(FACTORY_PREFIX + proposingFactory)
    if err != nil || propData == nil {
        return fmt.Errorf("proposing factory %s does not exist", proposingFactory)
    }
    var propFactory Factory
    json.Unmarshal(propData, &propFactory)
    if propFactory.AvailableCapacity < quantity {
        return fmt.Errorf("insufficient capacity: available=%.2f requested=%.2f", propFactory.AvailableCapacity, quantity)
    }
    targetData, err := ctx.GetStub().GetState(FACTORY_PREFIX + targetFactory)
    if err != nil || targetData == nil {
        return fmt.Errorf("target factory %s does not exist", targetFactory)
    }
    existing, err := ctx.GetStub().GetState(CAPACITY_SHARE_PREFIX + shareID)
    if err != nil {
        return err
    }
    if existing != nil {
        return fmt.Errorf("capacity share %s already exists", shareID)
    }
    share := CapacityShare{
        ShareID:          shareID,
        ProposingFactory: proposingFactory,
        TargetFactory:    targetFactory,
        ProductID:        propFactory.ProductID,
        Quantity:         quantity,
        Endorsed:         false,
        Executed:         false,
        CreatedAt:        time.Now().UTC().Format(time.RFC3339),
    }
    data, _ := json.Marshal(share)
    return ctx.GetStub().PutState(CAPACITY_SHARE_PREFIX+shareID, data)
}

func (lc *LogisticsContract) EndorseCapacityShare(ctx contractapi.TransactionContextInterface, shareID string, targetFactory string) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isFactory(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a factory MSP can endorse capacity shares (caller: %s)", mspID)
    }
    shareData, err := ctx.GetStub().GetState(CAPACITY_SHARE_PREFIX + shareID)
    if err != nil || shareData == nil {
        return fmt.Errorf("capacity share %s does not exist", shareID)
    }
    var share CapacityShare
    json.Unmarshal(shareData, &share)
    if share.TargetFactory != targetFactory {
        return fmt.Errorf("ACCESS_DENIED: only %s can endorse this proposal", share.TargetFactory)
    }
    if share.Endorsed {
        return fmt.Errorf("capacity share %s already endorsed", shareID)
    }
    share.Endorsed = true
    updated, _ := json.Marshal(share)
    return ctx.GetStub().PutState(CAPACITY_SHARE_PREFIX+shareID, updated)
}

func (lc *LogisticsContract) ExecuteCapacityShare(ctx contractapi.TransactionContextInterface, shareID string) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isFactory(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a factory MSP can execute capacity shares (caller: %s)", mspID)
    }
    shareData, err := ctx.GetStub().GetState(CAPACITY_SHARE_PREFIX + shareID)
    if err != nil || shareData == nil {
        return fmt.Errorf("capacity share %s does not exist", shareID)
    }
    var share CapacityShare
    json.Unmarshal(shareData, &share)
    if !share.Endorsed {
        return fmt.Errorf("capacity share %s has not been endorsed", shareID)
    }
    if share.Executed {
        return fmt.Errorf("capacity share %s already executed", shareID)
    }
    propData, _ := ctx.GetStub().GetState(FACTORY_PREFIX + share.ProposingFactory)
    var propFactory Factory
    json.Unmarshal(propData, &propFactory)
    if propFactory.AvailableCapacity < share.Quantity {
        return fmt.Errorf("proposing factory no longer has sufficient capacity")
    }
    propFactory.AvailableCapacity -= share.Quantity
    propFactory.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
    updatedProp, _ := json.Marshal(propFactory)
    ctx.GetStub().PutState(FACTORY_PREFIX+share.ProposingFactory, updatedProp)

    targetData, _ := ctx.GetStub().GetState(FACTORY_PREFIX + share.TargetFactory)
    var targetFac Factory
    json.Unmarshal(targetData, &targetFac)
    targetFac.AvailableCapacity += share.Quantity
    targetFac.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
    updatedTarget, _ := json.Marshal(targetFac)
    ctx.GetStub().PutState(FACTORY_PREFIX+share.TargetFactory, updatedTarget)

    share.Executed = true
    updated, _ := json.Marshal(share)
    return ctx.GetStub().PutState(CAPACITY_SHARE_PREFIX+shareID, updated)
}

// ============================================================
// HORIZONTAL: WAREHOUSE <-> WAREHOUSE
// ============================================================

func (lc *LogisticsContract) RequestInventoryTransfer(ctx contractapi.TransactionContextInterface, transferID string, requestingWarehouse string, sourceWarehouse string, quantity float64) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isWarehouse(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a warehouse MSP can request inventory transfers (caller: %s)", mspID)
    }
    if requestingWarehouse == sourceWarehouse {
        return fmt.Errorf("requesting and source warehouse must be different")
    }
    reqData, err := ctx.GetStub().GetState(WAREHOUSE_PREFIX + requestingWarehouse)
    if err != nil || reqData == nil {
        return fmt.Errorf("requesting warehouse %s does not exist", requestingWarehouse)
    }
    srcData, err := ctx.GetStub().GetState(WAREHOUSE_PREFIX + sourceWarehouse)
    if err != nil || srcData == nil {
        return fmt.Errorf("source warehouse %s does not exist", sourceWarehouse)
    }
    existing, err := ctx.GetStub().GetState(INVENTORY_TRANSFER_PREFIX + transferID)
    if err != nil {
        return err
    }
    if existing != nil {
        return fmt.Errorf("inventory transfer %s already exists", transferID)
    }
    var reqWH Warehouse
    json.Unmarshal(reqData, &reqWH)
    transfer := InventoryTransfer{
        TransferID:          transferID,
        RequestingWarehouse: requestingWarehouse,
        SourceWarehouse:     sourceWarehouse,
        ProductID:           reqWH.ProductID,
        Quantity:            quantity,
        Approved:            false,
        Executed:            false,
        CreatedAt:           time.Now().UTC().Format(time.RFC3339),
    }
    data, _ := json.Marshal(transfer)
    return ctx.GetStub().PutState(INVENTORY_TRANSFER_PREFIX+transferID, data)
}

func (lc *LogisticsContract) ApproveInventoryTransfer(ctx contractapi.TransactionContextInterface, transferID string, sourceWarehouse string) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isWarehouse(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a warehouse MSP can approve transfers (caller: %s)", mspID)
    }
    transferData, err := ctx.GetStub().GetState(INVENTORY_TRANSFER_PREFIX + transferID)
    if err != nil || transferData == nil {
        return fmt.Errorf("inventory transfer %s does not exist", transferID)
    }
    var transfer InventoryTransfer
    json.Unmarshal(transferData, &transfer)
    if transfer.SourceWarehouse != sourceWarehouse {
        return fmt.Errorf("ACCESS_DENIED: only %s can approve this transfer", transfer.SourceWarehouse)
    }
    if transfer.Approved {
        return fmt.Errorf("transfer %s already approved", transferID)
    }
    srcData, err := ctx.GetStub().GetState(WAREHOUSE_PREFIX + sourceWarehouse)
    if err != nil || srcData == nil {
        return fmt.Errorf("source warehouse %s does not exist", sourceWarehouse)
    }
    var srcWH Warehouse
    json.Unmarshal(srcData, &srcWH)
    if srcWH.CurrentStock < transfer.Quantity {
        return fmt.Errorf("insufficient stock: available=%.2f requested=%.2f", srcWH.CurrentStock, transfer.Quantity)
    }
    transfer.Approved = true
    updated, _ := json.Marshal(transfer)
    return ctx.GetStub().PutState(INVENTORY_TRANSFER_PREFIX+transferID, updated)
}

func (lc *LogisticsContract) ExecuteInventoryTransfer(ctx contractapi.TransactionContextInterface, transferID string) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isWarehouse(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a warehouse MSP can execute transfers (caller: %s)", mspID)
    }
    transferData, err := ctx.GetStub().GetState(INVENTORY_TRANSFER_PREFIX + transferID)
    if err != nil || transferData == nil {
        return fmt.Errorf("inventory transfer %s does not exist", transferID)
    }
    var transfer InventoryTransfer
    json.Unmarshal(transferData, &transfer)
    if !transfer.Approved {
        return fmt.Errorf("transfer %s has not been approved", transferID)
    }
    if transfer.Executed {
        return fmt.Errorf("transfer %s already executed", transferID)
    }
    srcData, _ := ctx.GetStub().GetState(WAREHOUSE_PREFIX + transfer.SourceWarehouse)
    var srcWH Warehouse
    json.Unmarshal(srcData, &srcWH)
    if srcWH.CurrentStock < transfer.Quantity {
        return fmt.Errorf("source warehouse no longer has sufficient stock")
    }
    srcWH.CurrentStock -= transfer.Quantity
    srcWH.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
    updatedSrc, _ := json.Marshal(srcWH)
    ctx.GetStub().PutState(WAREHOUSE_PREFIX+transfer.SourceWarehouse, updatedSrc)

    reqData, _ := ctx.GetStub().GetState(WAREHOUSE_PREFIX + transfer.RequestingWarehouse)
    var reqWH Warehouse
    json.Unmarshal(reqData, &reqWH)
    reqWH.CurrentStock += transfer.Quantity
    reqWH.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
    updatedReq, _ := json.Marshal(reqWH)
    ctx.GetStub().PutState(WAREHOUSE_PREFIX+transfer.RequestingWarehouse, updatedReq)

    transfer.Executed = true
    updated, _ := json.Marshal(transfer)
    return ctx.GetStub().PutState(INVENTORY_TRANSFER_PREFIX+transferID, updated)
}

// ============================================================
// HORIZONTAL: CLIENT <-> CLIENT
// ============================================================

func (lc *LogisticsContract) ProposeJointOrder(ctx contractapi.TransactionContextInterface, orderID string, initiatingClient string, participantsJSON string, productID string, proposedPrice float64) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isClient(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a client MSP can propose joint orders (caller: %s)", mspID)
    }
    clientData, err := ctx.GetStub().GetState(CLIENT_PREFIX + initiatingClient)
    if err != nil || clientData == nil {
        return fmt.Errorf("client %s does not exist", initiatingClient)
    }
    existing, err := ctx.GetStub().GetState(JOINT_ORDER_PREFIX + orderID)
    if err != nil {
        return err
    }
    if existing != nil {
        return fmt.Errorf("joint order %s already exists", orderID)
    }
    var participants []string
    if err := json.Unmarshal([]byte(participantsJSON), &participants); err != nil {
        return fmt.Errorf("invalid participants JSON: %v", err)
    }
    jointOrder := JointOrder{
        OrderID:              orderID,
        InitiatingClient:     initiatingClient,
        ParticipatingClients: participants,
        ClientCommitments:    make(map[string]float64),
        ProductID:            productID,
        TotalQuantity:        0,
        ProposedPrice:        proposedPrice,
        FinalPrice:           0,
        Finalized:            false,
        CreatedAt:            time.Now().UTC().Format(time.RFC3339),
    }
    data, _ := json.Marshal(jointOrder)
    return ctx.GetStub().PutState(JOINT_ORDER_PREFIX+orderID, data)
}

func (lc *LogisticsContract) CommitToJointOrder(ctx contractapi.TransactionContextInterface, orderID string, clientID string, quantity float64) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isClient(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a client MSP can commit to joint orders (caller: %s)", mspID)
    }
    orderData, err := ctx.GetStub().GetState(JOINT_ORDER_PREFIX + orderID)
    if err != nil || orderData == nil {
        return fmt.Errorf("joint order %s does not exist", orderID)
    }
    var jointOrder JointOrder
    json.Unmarshal(orderData, &jointOrder)
    if jointOrder.Finalized {
        return fmt.Errorf("joint order %s is already finalized", orderID)
    }
    isParticipant := clientID == jointOrder.InitiatingClient
    for _, p := range jointOrder.ParticipatingClients {
        if p == clientID {
            isParticipant = true
        }
    }
    if !isParticipant {
        return fmt.Errorf("ACCESS_DENIED: client %s is not a participant", clientID)
    }
    jointOrder.ClientCommitments[clientID] = quantity
    jointOrder.TotalQuantity = 0
    for _, q := range jointOrder.ClientCommitments {
        jointOrder.TotalQuantity += q
    }
    updated, _ := json.Marshal(jointOrder)
    return ctx.GetStub().PutState(JOINT_ORDER_PREFIX+orderID, updated)
}

func (lc *LogisticsContract) NegotiatePrice(ctx contractapi.TransactionContextInterface, orderID string, clientID string, newPrice float64) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isClient(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a client MSP can negotiate prices (caller: %s)", mspID)
    }
    orderData, err := ctx.GetStub().GetState(JOINT_ORDER_PREFIX + orderID)
    if err != nil || orderData == nil {
        return fmt.Errorf("joint order %s does not exist", orderID)
    }
    var jointOrder JointOrder
    json.Unmarshal(orderData, &jointOrder)
    if jointOrder.Finalized {
        return fmt.Errorf("joint order %s is already finalized", orderID)
    }
    isParticipant := clientID == jointOrder.InitiatingClient
    for _, p := range jointOrder.ParticipatingClients {
        if p == clientID {
            isParticipant = true
        }
    }
    if !isParticipant {
        return fmt.Errorf("ACCESS_DENIED: client %s is not a participant", clientID)
    }
    jointOrder.ProposedPrice = newPrice
    updated, _ := json.Marshal(jointOrder)
    return ctx.GetStub().PutState(JOINT_ORDER_PREFIX+orderID, updated)
}

func (lc *LogisticsContract) FinalizeJointOrder(ctx contractapi.TransactionContextInterface, orderID string, initiatingClient string) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isClient(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a client MSP can finalize joint orders (caller: %s)", mspID)
    }
    orderData, err := ctx.GetStub().GetState(JOINT_ORDER_PREFIX + orderID)
    if err != nil || orderData == nil {
        return fmt.Errorf("joint order %s does not exist", orderID)
    }
    var jointOrder JointOrder
    json.Unmarshal(orderData, &jointOrder)
    if jointOrder.InitiatingClient != initiatingClient {
        return fmt.Errorf("ACCESS_DENIED: only %s can finalize this order", jointOrder.InitiatingClient)
    }
    if jointOrder.Finalized {
        return fmt.Errorf("joint order %s already finalized", orderID)
    }
    if len(jointOrder.ClientCommitments) == 0 {
        return fmt.Errorf("no commitments received for joint order %s", orderID)
    }
    jointOrder.Finalized = true
    jointOrder.FinalPrice = jointOrder.ProposedPrice
    updated, _ := json.Marshal(jointOrder)
    return ctx.GetStub().PutState(JOINT_ORDER_PREFIX+orderID, updated)
}

// ============================================================
// PDC FUNCTIONS ? per-entity collections
// ============================================================

// StorePrivateCosts stores the calling factory's own cost data into its exclusive PDC collection.
func (lc *LogisticsContract) StorePrivateCosts(ctx contractapi.TransactionContextInterface, factoryID string, unitCost float64, margin float64) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isFactory(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a factory MSP can store costs (caller: %s)", mspID)
    }
    col, err := getFactoryCollection(mspID)
    if err != nil {
        return err
    }
    costs := FactoryPrivateCosts{FactoryID: factoryID, UnitCost: unitCost, Margin: margin}
    data, _ := json.Marshal(costs)
    if err := ctx.GetStub().PutPrivateData(col, "COSTS_"+factoryID, data); err != nil {
        return fmt.Errorf("failed to store private costs in %s: %v", col, err)
    }
    h, _ := hashJSON(costs)
    return ctx.GetStub().PutState(COSTS_HASH_PREFIX+factoryID, []byte(h))
}

// StorePrivatePricing stores the calling warehouse's own pricing into its exclusive PDC collection.
func (lc *LogisticsContract) StorePrivatePricing(ctx contractapi.TransactionContextInterface, warehouseID string, storageCost float64, markup float64) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isWarehouse(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a warehouse MSP can store pricing (caller: %s)", mspID)
    }
    col, err := getWarehouseCollection(mspID)
    if err != nil {
        return err
    }
    pricing := WarehousePrivatePricing{WarehouseID: warehouseID, StorageCost: storageCost, Markup: markup}
    data, _ := json.Marshal(pricing)
    if err := ctx.GetStub().PutPrivateData(col, "PRICING_"+warehouseID, data); err != nil {
        return fmt.Errorf("failed to store private pricing in %s: %v", col, err)
    }
    h, _ := hashJSON(pricing)
    return ctx.GetStub().PutState(PRICING_HASH_PREFIX+warehouseID, []byte(h))
}

// StorePrivateBudget stores the calling client's own budget into its exclusive PDC collection.
func (lc *LogisticsContract) StorePrivateBudget(ctx contractapi.TransactionContextInterface, clientID string, maxPrice float64, totalBudget float64) error {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return err
    }
    if !isClient(mspID) {
        return fmt.Errorf("ACCESS_DENIED: only a client MSP can store budgets (caller: %s)", mspID)
    }
    col, err := getClientCollection(mspID)
    if err != nil {
        return err
    }
    budget := ClientPrivateBudget{ClientID: clientID, MaxPricePerUnit: maxPrice, TotalBudget: totalBudget}
    data, _ := json.Marshal(budget)
    if err := ctx.GetStub().PutPrivateData(col, "BUDGET_"+clientID, data); err != nil {
        return fmt.Errorf("failed to store private budget in %s: %v", col, err)
    }
    h, _ := hashJSON(budget)
    return ctx.GetStub().PutState(BUDGET_HASH_PREFIX+clientID, []byte(h))
}

// QueryOwnPrivateData returns the caller's own private data from its exclusive collection.
func (lc *LogisticsContract) QueryOwnPrivateData(ctx contractapi.TransactionContextInterface, entityID string) (string, error) {
    mspID, err := getCallerMSP(ctx)
    if err != nil {
        return "", err
    }
    var col, key string
    if isFactory(mspID) {
        col, err = getFactoryCollection(mspID)
        key = "COSTS_" + entityID
    } else if isWarehouse(mspID) {
        col, err = getWarehouseCollection(mspID)
        key = "PRICING_" + entityID
    } else if isClient(mspID) {
        col, err = getClientCollection(mspID)
        key = "BUDGET_" + entityID
    } else {
        return "", fmt.Errorf("ACCESS_DENIED: unknown MSP type (caller: %s)", mspID)
    }
    if err != nil {
        return "", err
    }
    data, err := ctx.GetStub().GetPrivateData(col, key)
    if err != nil {
        return "", fmt.Errorf("failed to read private data from %s: %v", col, err)
    }
    if data == nil {
        return "", fmt.Errorf("no private data found in %s for key %s", col, key)
    }
    return string(data), nil
}

// QueryCompetitorPublicData returns another entity's public ledger data and hash proof only.
func (lc *LogisticsContract) QueryCompetitorPublicData(ctx contractapi.TransactionContextInterface, entityType string, entityID string) (string, error) {
    var key string
    switch entityType {
    case "factory":
        key = FACTORY_PREFIX + entityID
    case "warehouse":
        key = WAREHOUSE_PREFIX + entityID
    case "client":
        key = CLIENT_PREFIX + entityID
    default:
        return "", fmt.Errorf("unknown entityType %s", entityType)
    }
    data, err := ctx.GetStub().GetState(key)
    if err != nil || data == nil {
        return "", fmt.Errorf("entity %s/%s not found", entityType, entityID)
    }
    hashKey := COSTS_HASH_PREFIX + entityID
    hashData, _ := ctx.GetStub().GetState(hashKey)
    result := map[string]interface{}{
        "publicData":          json.RawMessage(data),
        "privateDataHashProof": string(hashData),
        "privateDataAccessible": false,
    }
    out, _ := json.Marshal(result)
    return string(out), nil
}

// VerifyPrivacyBoundary demonstrates that a competitor's private collection returns access denied.
func (lc *LogisticsContract) VerifyPrivacyBoundary(ctx contractapi.TransactionContextInterface, targetMSP string, targetEntityID string) (string, error) {
    callerMSP, err := getCallerMSP(ctx)
    if err != nil {
        return "", err
    }
    var col, key string
    switch targetMSP {
    case "FacLivMSP":
        col, key = COLLECTION_COSTS_LIV, "COSTS_"+targetEntityID
    case "FacBriMSP":
        col, key = COLLECTION_COSTS_BRI, "COSTS_"+targetEntityID
    case "WhNewMSP":
        col, key = COLLECTION_PRICING_NEW, "PRICING_"+targetEntityID
    case "WhBirMSP":
        col, key = COLLECTION_PRICING_BIR, "PRICING_"+targetEntityID
    case "WhLonMSP":
        col, key = COLLECTION_PRICING_LON, "PRICING_"+targetEntityID
    case "WhExeMSP":
        col, key = COLLECTION_PRICING_EXE, "PRICING_"+targetEntityID
    default:
        return "", fmt.Errorf("unknown targetMSP %s", targetMSP)
    }
    data, err := ctx.GetStub().GetPrivateData(col, key)
    accessible := err == nil && data != nil
    result := map[string]interface{}{
        "callerMSP":             callerMSP,
        "targetMSP":             targetMSP,
        "targetCollection":      col,
        "privateDataAccessible": accessible,
        "cryptographicBoundary": !accessible,
    }
    out, _ := json.Marshal(result)
    return string(out), nil
}

// ============================================================
// QUERY FUNCTIONS
// ============================================================

func (lc *LogisticsContract) QueryFactory(ctx contractapi.TransactionContextInterface, factoryID string) (*Factory, error) {
    data, err := ctx.GetStub().GetState(FACTORY_PREFIX + factoryID)
    if err != nil || data == nil {
        return nil, fmt.Errorf("factory %s not found", factoryID)
    }
    var factory Factory
    json.Unmarshal(data, &factory)
    return &factory, nil
}

func (lc *LogisticsContract) QueryWarehouse(ctx contractapi.TransactionContextInterface, warehouseID string) (*Warehouse, error) {
    data, err := ctx.GetStub().GetState(WAREHOUSE_PREFIX + warehouseID)
    if err != nil || data == nil {
        return nil, fmt.Errorf("warehouse %s not found", warehouseID)
    }
    var warehouse Warehouse
    json.Unmarshal(data, &warehouse)
    return &warehouse, nil
}

func (lc *LogisticsContract) QueryClient(ctx contractapi.TransactionContextInterface, clientID string) (*Client, error) {
    data, err := ctx.GetStub().GetState(CLIENT_PREFIX + clientID)
    if err != nil || data == nil {
        return nil, fmt.Errorf("client %s not found", clientID)
    }
    var client Client
    json.Unmarshal(data, &client)
    return &client, nil
}

func (lc *LogisticsContract) QueryShipment(ctx contractapi.TransactionContextInterface, shipmentID string) (*Shipment, error) {
    data, err := ctx.GetStub().GetState(SHIPMENT_PREFIX + shipmentID)
    if err != nil || data == nil {
        return nil, fmt.Errorf("shipment %s not found", shipmentID)
    }
    var shipment Shipment
    json.Unmarshal(data, &shipment)
    return &shipment, nil
}

func (lc *LogisticsContract) QueryOrder(ctx contractapi.TransactionContextInterface, orderID string) (*Order, error) {
    data, err := ctx.GetStub().GetState(ORDER_PREFIX + orderID)
    if err != nil || data == nil {
        return nil, fmt.Errorf("order %s not found", orderID)
    }
    var order Order
    json.Unmarshal(data, &order)
    return &order, nil
}

func (lc *LogisticsContract) QueryCapacityShare(ctx contractapi.TransactionContextInterface, shareID string) (*CapacityShare, error) {
    data, err := ctx.GetStub().GetState(CAPACITY_SHARE_PREFIX + shareID)
    if err != nil || data == nil {
        return nil, fmt.Errorf("capacity share %s not found", shareID)
    }
    var share CapacityShare
    json.Unmarshal(data, &share)
    return &share, nil
}

func (lc *LogisticsContract) QueryInventoryTransfer(ctx contractapi.TransactionContextInterface, transferID string) (*InventoryTransfer, error) {
    data, err := ctx.GetStub().GetState(INVENTORY_TRANSFER_PREFIX + transferID)
    if err != nil || data == nil {
        return nil, fmt.Errorf("inventory transfer %s not found", transferID)
    }
    var transfer InventoryTransfer
    json.Unmarshal(data, &transfer)
    return &transfer, nil
}

func (lc *LogisticsContract) GetTransactionHistory(ctx contractapi.TransactionContextInterface, key string) (string, error) {
    iterator, err := ctx.GetStub().GetHistoryForKey(key)
    if err != nil {
        return "", fmt.Errorf("failed to get history for key %s: %v", key, err)
    }
    defer iterator.Close()
    var results []map[string]interface{}
    for iterator.HasNext() {
        record, err := iterator.Next()
        if err != nil {
            return "", err
        }
        entry := map[string]interface{}{
            "txID":      record.TxId,
            "timestamp": record.Timestamp.String(),
            "isDelete":  record.IsDelete,
            "value":     string(record.Value),
        }
        results = append(results, entry)
    }
    out, _ := json.Marshal(results)
    return string(out), nil
}
