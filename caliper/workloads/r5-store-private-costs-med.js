'use strict';
const { WorkloadModuleBase } = require('@hyperledger/caliper-core');

class StorePrivateCostsMedWorkload extends WorkloadModuleBase {
    constructor() { super(); this.txIndex = 0; }
    async submitTransaction() {
        this.txIndex++;
        const cost = (50 + (this.txIndex % 10)).toString();
        const request = {
            contractId: this.roundArguments.contractID,
            contractFunction: 'StorePrivateCosts',
            invokerIdentity: this.roundArguments.identity,
            contractArguments: ['FAC-LIV', cost, '18'],
            readOnly: false
        };
        await this.sutAdapter.sendRequests(request);
    }
}
function createWorkloadModule() { return new StorePrivateCostsMedWorkload(); }
module.exports.createWorkloadModule = createWorkloadModule;
