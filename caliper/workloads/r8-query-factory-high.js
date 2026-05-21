'use strict';
const { WorkloadModuleBase } = require('@hyperledger/caliper-core');

class QueryFactoryHighWorkload extends WorkloadModuleBase {
    async submitTransaction() {
        const request = {
            contractId: this.roundArguments.contractID,
            contractFunction: 'QueryFactory',
            invokerIdentity: this.roundArguments.identity,
            contractArguments: ['FAC-LIV'],
            readOnly: true
        };
        await this.sutAdapter.sendRequests(request);
    }
}
function createWorkloadModule() { return new QueryFactoryHighWorkload(); }
module.exports.createWorkloadModule = createWorkloadModule;
