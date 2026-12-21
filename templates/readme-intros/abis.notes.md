### further information

Without the --verbose option, the result is a compacted form of the ABI. Add --verbose for full details.

**What chifra tells Sourcify and Etherscan.** Each request names the client as
`chifra/<version> (+https://trueblocks.io)`, as Sourcify's fair-use rules ask, so these services
can tell that a request came from chifra and which version.

**Pacing and limits.** chifra sends at most 5 requests a second to Etherscan and 10 a second to
Sourcify. When a service says it is being asked too fast, chifra slows down and tries again, up to
four times. Any single request that takes longer than 20 seconds is treated as a failure.

The `chifra abis --find` option scans the cross product of two sets. The first set contains more than 100,000 function and event
names. The second set contains approximately 700 function signatures. The cross product of these two sets creates 70,000,000
combinations of name(signature) each of which is hashed to create either a four-byte or a 32-byte hash. Very infrequently,
the tool will find matches for an otherwise unknown signatures.
