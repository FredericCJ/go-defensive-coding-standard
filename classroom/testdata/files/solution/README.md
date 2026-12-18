<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Print order solution

A single read might contain only the opening brace. Another read may
deliver useful bytes alongside EOF. Account for bytes and terminal status
together. One extra byte distinguishes a complete frame at the limit
from a longer input. The idle counter bounds empty reads. A reader that
blocks inside a call still needs a separate deadline or interruption path.

A struct decoder can accept differently capitalized field names and a
later value can replace an earlier one. Inspect the opening object, the
exact decoded key, one typed integer and the closing delimiter. A second
key fails where the closing delimiter is required. Check the stream ends
after permissible whitespace before returning the count.
