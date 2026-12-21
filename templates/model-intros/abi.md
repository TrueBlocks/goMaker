An ABI describes an Application Binary Interface -- in other words, the [Function](/data-model/other/#function)
and Event signatures for a given smart contract. Along with [Names](/data-model/accounts/#names) the
use of ABIs goes a very long way towards making your Ethereum data much more understandable.

Similar to names of addresses, ABI files are not available on-chain which means they must be
acquired somewhere. TrueBlocks asks Sourcify first, which needs no API key, and then Etherscan,
if you have an Etherscan API key. A key is optional, but it may find more contracts, since some
are verified on one service and not the other.
