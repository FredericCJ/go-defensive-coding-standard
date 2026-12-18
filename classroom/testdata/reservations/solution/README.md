<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Equipment desk solution

A successful retry asks about an earlier commitment. Looking at current
stock first can reject a booking the clerk already made. Key each receipt
by room and operation. Check its original quantity on replay before
admitting a new reservation. Only a fresh, valid booking changes stock.

The in-memory desk assumes a single clerk and a short session. For a
real service, bind the room to an authorized principal, persist the receipt
and stock change atomically, and specify a replay horizon. Test crashes
and concurrent requests separately before making an integrity claim.
