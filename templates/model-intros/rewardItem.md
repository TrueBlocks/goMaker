A `reward item` is one payment made by a block: the miner's base reward, its nephew reward for
including uncles, its fee (the tips paid by the block's transactions), or one uncle's reward.
TrueBlocks works these out once per block and keeps them in the block's
[payouts](#payouts), so that statements for miners and uncle miners can be built without
asking the node again. Reward items are not shown in any output.
