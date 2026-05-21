'use strict';
const { WorkloadModuleBase } = require('@hyperledger/caliper-core');

class QueryOwnPrivateDataHighWorkload extends WorkloadModuleBase {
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
function createWorkloadModule() { return new QueryOwnPrivateDataHighWorkload(); }
module.exports.createWorkloadModule = createWorkloadModule;
