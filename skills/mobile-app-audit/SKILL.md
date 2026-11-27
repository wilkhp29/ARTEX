---
name: mobile-app-audit
description: "Assess explicitly in-scope Android and iOS apps through artifact identification, bounded static review, and controlled-device validation."
---

# Mobile application assessment

Use this playbook only for an app or mobile artifact explicitly listed by the current program. A package identifier, app-store link, API, domain, backend, or linked third-party SDK does not expand scope by itself. Follow the strictest current policy for accounts, devices, automation, data, and testing methods.

## Intake and artifact identity

Record the policy URL and date checked, exact eligible app/package identifiers and store/build links, platform, version/build, signing identity when available, permitted test methods, account requirements, and excluded behaviors. For each artifact, record its source and SHA-256 before analysis. Keep Android and iOS artifacts and findings separate.

If the policy lists only a website or API, do not assume the related mobile app is in scope. If it lists an app but no backend, do not test hosts extracted from the binary until those exact hosts are separately confirmed in scope. Redirects and deep links are subject to the same rule.

## Static review

1. Prefer the existing `rea` reverse-engineering MCP when it is configured and visible to the assigned ARTEX agent. Load its specific tool schema on demand, analyze one artifact at a time, and close the analysis session when finished. `rea` reads artifacts; it does not execute them.
2. If `rea` is unavailable, identify the installed tools before use (`jadx`, `apktool`, `apksigner`, `aapt`, or equivalent). If a needed tool is absent, state the exact dependency. Use a human-approved ARTEX install request only for supported package sources; otherwise have the operator provision it. Do not fetch binaries from links found inside the target app.
3. Android review can cover the manifest, exported activities/services/receivers/providers, intent filters and deep links, permissions, network security configuration, WebViews, backup/debug settings, local storage, cryptographic use, and authentication/session handling.
4. iOS review can cover `Info.plist`, URL schemes/universal links, entitlements, ATS settings, WebViews, keychain and local storage use, logging, embedded configuration, and authentication/session handling. State clearly when encryption or signing prevents inspection; do not bypass protections unless the program permits the exact method.
5. Treat endpoints, keys, certificates, and feature flags in a package as leads. Public client configuration or a public API key is not a vulnerability without a demonstrated eligible impact. Do not retain or print live tokens, credentials, personal data, or customer records.

## Dynamic validation

- Use only a researcher-controlled emulator/device, test account, data, and network. Confirm the app build and account before capturing traffic.
- Use an interception proxy or instrumentation only when the program permits it. A certificate-pinning observation is not permission to bypass pinning; jailbreak/root, Frida, hooks, repackaging, and anti-tamper bypass require explicit policy allowance.
- Validate one source-grounded behavior at a time. Do not brute force, spam notifications, affect another user's account, make purchases, move funds, or trigger destructive account/device actions.
- Keep any discovered backend traffic inside the explicit allowlist. Stop on redirects or requests to out-of-scope hosts; record the boundary and do not follow them.
- Preserve only minimal redacted evidence: app version/hash, relevant component or method, controlled account/device role, observed request/response summary, and reproducible impact.

## Finding standard

A candidate is reportable only when the app is an eligible asset, the tested method is allowed, and the issue crosses a real security boundary or causes an unintended security-relevant effect. Distinguish a confirmed result from a static lead, explain attacker preconditions, and provide a safe reproduction using controlled resources. Missing hardening settings, a scanner alert, an embedded public value, or an issue requiring a prohibited device/account bypass is not a confirmed bounty finding.

Do not submit reports, contact the program, or disclose findings unless the operator explicitly authorizes it. When no eligible issue is confirmed, state which app surfaces were reviewed and the limits of the analysis; do not claim the entire app was tested from static inspection alone.
