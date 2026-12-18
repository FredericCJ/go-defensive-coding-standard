<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Grade importer solution

A truncated file can look like a complete valid batch. Check the byte
length of this already buffered input before parsing it. A streaming
source would need a separately bounded read.

An absent map key and a recorded zero both produce the integer zero.
The two-result lookup distinguishes them. Check the live map and the
pending batch separately. Parse and range-check each score before adding
it to the pending map. Only an ordinary end of input permits publication.

The final copy assumes exclusive access. Concurrent readers would need
a synchronization or snapshot protocol around publication.
