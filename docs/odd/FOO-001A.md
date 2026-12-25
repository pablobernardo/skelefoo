# FOO-001A — Skele Filesystem Layout v1

**Proposed · documentation only.** The accepted assessment informs the [layout proposal](../engineering/filesystem-layout.md); it does not migrate existing installations or change [FOO-001](FOO-001.md).

## Review criteria

- Trace the precedence examples, including invalid overrides and denied access, without creating directories.
- Check that ownership, retention and recovery protect user edits, other products and externally managed installations.
- Distinguish recommended locations and platform choices from verifiable requirements and existing test evidence.

No resolver, installer, inventory schema or migration mechanism is part of this increment. [Local skill inspection](../design.md#first-priorities) remains separate.
