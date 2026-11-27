---
name: web3-audit
description: "Review explicitly in-scope Web3 applications and smart contracts with source-first analysis, local invariant tests, and strict chain and funds safety."
---

# Web3 application and smart-contract assessment

Use this playbook only when the current task explicitly includes the contract, repository, or Web3 application being reviewed. Treat policy and the task's exact scope as the authorization boundary. A website, token, bridge, repository dependency, or contract discovered from another asset is not automatically in scope.

## Intake and asset identity

Before analysis, record:

- Program policy URL and date checked, eligible impact, exclusions, rate limits, and PoC requirements.
- Exact chain name and chain ID, contract addresses, repository and branch/commit, and whether local fork tests are allowed.
- For proxies, the proxy address, implementation address, admin/beacon, compiler settings, and evidence that the source corresponds to deployed bytecode.
- Allowed accounts, wallets, tokens, RPC endpoints, and whether any interaction with a live deployment is allowed.

Do not treat an address, chain, implementation, linked protocol, or repository as in scope unless the policy or operator explicitly includes it. If deployed source cannot be matched to the target, mark source-based conclusions as unverified.

## Safe analysis sequence

1. Map roles, trust boundaries, assets, external calls, oracle assumptions, signatures, upgrades, and state transitions from eligible source and documentation.
2. Write a small number of concrete invariants before using analysis tools. Examples: total shares remain backed by assets; only the intended role can upgrade; a signature cannot be replayed across chain, contract, user, or nonce; a bridge message is accepted once and only from the configured peer.
3. Review the relevant paths manually. Prioritize initialization and role transitions, proxy/storage layout, accounting and rounding, callbacks/reentrancy, oracle freshness and decimal conversion, signature domain separation/replay, bridge verification/finality, and pause/withdrawal state machines.
4. Use installed tools only after verifying their identity and version. Foundry (`forge`, `cast`, `anvil`) is useful for compilation and local tests; Slither for static leads; Echidna or Consensys Medusa for invariant fuzzing; symbolic tools for a narrow, source-grounded hypothesis. A detector or fuzz result is a lead, not a finding.
5. Validate a candidate in a local test deployment or an explicitly permitted local fork, using mocks and researcher-controlled actors. Keep any writes inside the local simulation. `cast call` is read-only; never broadcast transactions, sign with a live wallet, submit state-changing calls, or move real funds unless both the current policy and operator explicitly permit that exact action.
6. Compare the failing case with a safe control and preserve the smallest reproducible local test. Stop if validation would affect another user, live balance, or public chain state.

## Tool and environment checks

- Use the configured scope gate and request ledger for any RPC or HTTP call. An RPC endpoint or chain ID does not grant permission to query every contract on that chain.
- Check `command -v` and a version/help command before invoking a specialist tool. In particular, identify the EVM fuzzer binary; a command named `medusa` can refer to an unrelated network login tool. Prefer an explicitly identified `medusa-evm` when that is the installed Consensys Medusa executable.
- If a required tool is missing, report the exact tool and why it is needed. Use ARTEX's human-reviewed installation request only when the tool has a supported, pinned installation source; otherwise ask the operator to provision it. Never download and execute an unreviewed installer from a task target.
- If the project cannot be built with the available compiler/toolchain, record the limitation and continue with bounded source review; do not silently substitute versions or mutate project dependencies.

## Finding standard

A candidate is reportable only when the exact asset and issue class are eligible, the root cause is reachable under the stated attacker role, and a safe reproduction demonstrates a security-relevant effect beyond intended permissions. Explain preconditions and the causal path, include the commit/address and minimal local test, distinguish confirmed behavior from inference, and redact secrets or user data. Scanner output, a suspicious pattern, a public configuration value, or a failed invariant without a demonstrated security impact is not enough.

Do not submit reports, contact a program, or disclose findings unless the operator explicitly authorizes that action. If no eligible issue is confirmed, summarize only the paths and invariants actually reviewed; never claim exhaustive coverage from a short pass.
