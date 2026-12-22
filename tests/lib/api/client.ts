import { expect, type APIRequestContext, type APIResponse } from "@playwright/test";
import { User } from "../users/create";

/**
 * Sends a ConnectRPC request using the JSON protocol, and returns the response also when the server refuses it
 * @param request The playwright request context
 * @param method The full method path, eg: "users.v1.UserService/Create"
 * @param body The request message, as JSON
 * @param token The optional JWT to authenticate with
 */
export async function sendRPC(
  request: APIRequestContext,
  method: string,
  body: object,
  token?: string,
): Promise<APIResponse> {
  const headers: Record<string, string> = { "Content-Type": "application/json" };
  if (token) headers["Authorization"] = `Bearer ${token}`;

  return request.post(`/${method}`, { headers, data: body });
}

/**
 * Calls a ConnectRPC method and returns its answer, failing the test when the server refuses it.
 * Takes the same parameters as {@link sendRPC}
 */
export async function callRPC<T>(
  request: APIRequestContext,
  method: string,
  body: object,
  token?: string,
): Promise<T> {
  const response = await sendRPC(request, method, body, token);
  expect(response.ok(), `${method}: ${await response.text()}`).toBeTruthy();

  return (await response.json()) as T;
}

/**
 * Creates the user account and logs in, returning the JWT
 */
export async function createUserAndLogin(
  request: APIRequestContext,
  user: User,
): Promise<string> {
  await callRPC(request, "users.v1.UserService/Create", {
    username: user.name,
    password: user.password,
  });

  return login(request, user);
}

/**
 * Logs in the user, returning the JWT
 */
export async function login(
  request: APIRequestContext,
  user: User,
): Promise<string> {
  const resp = await callRPC<{ token: string }>(
    request,
    "users.v1.LoginService/Login",
    { username: user.name, password: user.password },
  );

  return resp.token;
}
