'use strict';
const { WorkloadModuleBase } = require('@hyperledger/caliper-core');
class StorePrivateCostsAltWorkload extends WorkloadModuleBase {
    constructor() { super(); this.txIndex = 0; }
    async submitTransaction() {
        this.txIndex++;
        const cost = (55 + (this.txIndex % 5)).toString();
        const request = {
            contractId: this.roundArguments.contractID,
            contractFunction: 'StorePrivateCosts',
            invokerIdentity: this.roundArguments.identity,
            contractArguments: ['FAC-LIV', cost, '20'],
            readOnly: false
        };
        await this.sutAdapter.sendRequests(request);
    }
}
function createWorkloadModule() { return new StorePrivateCostsAltWorkload(); }
module.exports.createWorkloadModule = createWorkloadModule;
