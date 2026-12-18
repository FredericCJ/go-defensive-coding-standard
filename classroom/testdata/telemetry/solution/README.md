<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Sensor collector solution

A borrowed slice may expose unused capacity in the device's buffer.
A subsequent append can overwrite bytes the device never offered.
Copy samples into a bounded collector-owned allocation. Check remaining
space before every append. Clone snapshots before handing them to callers.

Shrinking a slice leaves data visible through its capacity. Clear the
entire owned backing region at reset. The test inspects this storage
directly after reset. This exercise says nothing about other copies held
by devices, snapshots, logs or the runtime. Its payload bound excludes
object metadata, temporary storage and all caller allocations.
