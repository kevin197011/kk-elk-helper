// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

/** True only when both mousedown and click landed on the overlay (FR-CORE-WEB-21). */
export function overlayGestureCloses(downOnOverlay: boolean, clickOnOverlay: boolean): boolean {
	return downOnOverlay && clickOnOverlay;
}
