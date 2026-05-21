'use strict';
const { WorkloadModuleBase } = require('@hyperledger/caliper-core');
class InitiateShipmentMedWorkload extends WorkloadModuleBase {
    constructor() { super(); this.txIndex = 0; }
    async initializeWorkloadModule(workerIndex, totalWorkers, roundIndex, roundArguments, sutAdapter, sutContext) {
        await super.initializeWorkloadModule(workerIndex, totalWorkers, roundIndex, roundArguments, sutAdapter, sutContext);
        this.workerIndex = workerIndex;
        this.factoryID = workerIndex % 2 === 0 ? 'FAC-LIV' : 'FAC-BRI';
        this.warehouseID = workerIndex % 2 === 0 ? 'WH-LON' : 'WH-EXE';
    }
    async submitTransaction() {
        this.txIndex++;
        const shipmentID = `SHP-R2-W${this.workerIndex}-T${this.txIndex}-${Date.now()}`;
        const request = {
            contractId: this.roundArguments.contractID,
            contractFunction: 'InitiateShipment',
            invokerIdentity: this.roundArguments.identity,
            contractArguments: [shipmentID, this.factoryID, this.warehouseID, '1'],
            readOnly: false
        };
        await this.sutAdapter.sendRequests(request);
    }
}
function createWorkloadModule() { return new InitiateShipmentMedWorkload(); }
module.exports.createWorkloadModule = createWorkloadModule;
