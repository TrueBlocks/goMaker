A `reward group` holds what one block paid outside its transactions: its withdrawals and its
[reward items](#rewarditem) (the miner's base, nephew and fee rewards and each uncle's reward).
TrueBlocks keeps one per block in the `rewards` cache, apart from the [block](#block), so that
statements for miners, uncle miners and withdrawal recipients can be built from the cache without
caching whole blocks. Reward groups are not shown in any output.
