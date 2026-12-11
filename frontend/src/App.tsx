// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

import { Navigate, Route, Routes, useNavigate } from "react-router-dom";
import { useCallback } from "react";
import { api, clearToken, useSession, i18nT } from "@kkcore/web";
import { can, canWrite, type User } from "./lib/types";
import { unwrapData } from "./lib/util";
import { RoleCtx } from "./lib/role";
import { ErrorBoundary } from "./components/ErrorBoundary";
import { Shell } from "./components/Shell";
import { Login } from "./pages/Login";
import { SsoCallback } from "./pages/SsoCallback";
import { Dashboard } from "./pages/Dashboard";
import { Rules } from "./pages/Rules";
import { Alerts } from "./pages/Alerts";
import { Sources } from "./pages/Sources";
import { Channels } from "./pages/Channels";
import { Users } from "./pages/Users";
import { Roles } from "./pages/Roles";
import { Authorizations } from "./pages/Authorizations";
import { Settings } from "./pages/Settings";

function AuthedApp() {
	const nav = useNavigate();
	const fetchMe = useCallback(async () => {
		const user = unwrapData<User>(await api<User>("/auth/me"));
		if (user.id == null || !user.username || !user.role)
			throw new Error("invalid session");
		return user;
	}, []);
	const { user, booting, clearSession } = useSession(fetchMe);

	async function logout() {
		try {
			await api("/auth/logout", { method: "POST" });
		} catch {
			/* ignore */
		}
		clearToken();
		clearSession();
		nav("/login");
	}

	if (booting) return <p className="loading">{i18nT("common.loading")}</p>;
	if (!user) return <Navigate to="/login" replace />;

	const isAdmin = user.role === "admin" || can(user, "roles:write");

	return (
		<ErrorBoundary>
			<RoleCtx.Provider value={{ canWrite: canWrite(user.role), isAdmin }}>
				<Shell user={user} onLogout={logout}>
					<Routes>
						<Route index element={<Dashboard />} />
						<Route path="rules" element={<Rules />} />
						<Route
							path="rules/new"
							element={<Navigate to="/rules" replace />}
						/>
						<Route
							path="rules/:id/edit"
							element={<Navigate to="/rules" replace />}
						/>
						<Route path="alerts" element={<Alerts />} />
						<Route path="sources" element={<Sources />} />
						<Route path="channels" element={<Channels />} />
						<Route
							path="settings"
							element={
								can(user, "settings:write") ? (
									<Settings />
								) : (
									<Navigate to="/" replace />
								)
							}
						/>
						<Route
							path="users"
							element={
								can(user, "users:read") || can(user, "users:write") ? (
									<Users currentUser={user} />
								) : (
									<Navigate to="/" replace />
								)
							}
						/>
						<Route
							path="roles"
							element={
								can(user, "roles:read") ? (
									<Roles />
								) : (
									<Navigate to="/" replace />
								)
							}
						/>
						<Route
							path="authorizations"
							element={
								can(user, "roles:write") ? (
									<Authorizations />
								) : (
									<Navigate to="/" replace />
								)
							}
						/>
						{/* legacy paths */}
						<Route
							path="es-configs"
							element={<Navigate to="/sources" replace />}
						/>
						<Route
							path="lark-configs"
							element={<Navigate to="/channels" replace />}
						/>
						<Route
							path="sso-config"
							element={<Navigate to="/settings" replace />}
						/>
						<Route
							path="cleanup-config"
							element={<Navigate to="/settings" replace />}
						/>
						<Route path="*" element={<Navigate to="/" replace />} />
					</Routes>
				</Shell>
			</RoleCtx.Provider>
		</ErrorBoundary>
	);
}

export default function App() {
	return (
		<Routes>
			<Route path="/login" element={<Login />} />
			<Route path="/sso-callback" element={<SsoCallback />} />
			<Route path="/*" element={<AuthedApp />} />
		</Routes>
	);
}
