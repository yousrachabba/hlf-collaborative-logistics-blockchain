'use strict';
const { WorkloadModuleBase } = require('@hyperledger/caliper-core');

class QueryOwnPrivateDataWorkload extends WorkloadModuleBase {
    async submitTransaction() {
        const request = {
            contractId: this.roundArguments.contractID,
            contractFunction: 'QueryOwnPrivateData',
            invokerIdentity: this.roundArguments.identity,
            contractArguments: ['FAC-LIV'],
            readOnly: true
        };
        await this.sutAdapter.sendRequests(request);
    }
}
function createWorkloadModule() { return new QueryOwnPrivateDataWorkload(); }
module.exports.createWorkloadModule = createWorkloadModule;
