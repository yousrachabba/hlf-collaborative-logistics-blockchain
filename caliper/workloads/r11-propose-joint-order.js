'use strict';
const { WorkloadModuleBase } = require('@hyperledger/caliper-core');
class ProposeCapacityShareWorkload extends WorkloadModuleBase {
    constructor() { super(); this.txIndex = 0; }
    async initializeWorkloadModule(workerIndex, totalWorkers, roundIndex, roundArguments, sutAdapter, sutContext) {
        await super.initializeWorkloadModule(workerIndex, totalWorkers, roundIndex, roundArguments, sutAdapter, sutContext);
        this.workerIndex = workerIndex;
    }
    async submitTransaction() {
        this.txIndex++;
        const shareID = `SHR-R11-W${this.workerIndex}-${this.txIndex}-${Date.now()}`;
        const request = {
            contractId: this.roundArguments.contractID,
            contractFunction: 'ProposeCapacityShare',
            invokerIdentity: this.roundArguments.identity,
            contractArguments: [shareID, 'FAC-LIV', 'FAC-BRI', '1'],
            readOnly: false
        };
        await this.sutAdapter.sendRequests(request);
    }
}
function createWorkloadModule() { return new ProposeCapacityShareWorkload(); }
module.exports.createWorkloadModule = createWorkloadModule;
