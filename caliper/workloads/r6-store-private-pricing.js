'use strict';
const { WorkloadModuleBase } = require('@hyperledger/caliper-core');
class StorePrivateCostsBriWorkload extends WorkloadModuleBase {
    constructor() { super(); this.txIndex = 0; }
    async submitTransaction() {
        this.txIndex++;
        const cost = (45 + (this.txIndex % 8)).toString();
        const request = {
            contractId: this.roundArguments.contractID,
            contractFunction: 'StorePrivateCosts',
            invokerIdentity: this.roundArguments.identity,
            contractArguments: ['FAC-LIV', cost, '19'],
            readOnly: false
        };
        await this.sutAdapter.sendRequests(request);
    }
}
function createWorkloadModule() { return new StorePrivateCostsBriWorkload(); }
module.exports.createWorkloadModule = createWorkloadModule;
