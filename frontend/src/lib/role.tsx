// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { createContext, useContext } from "react";

export const RoleCtx = createContext({ canWrite: false, isAdmin: false });

export function useRole() {
	return useContext(RoleCtx);
}
