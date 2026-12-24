import { expect, type APIRequestContext, type APIResponse } from "@playwright/test";
import { User } from "../users/create";
import { callRPC, sendRPC } from "./client";

/**
 * A logged in user of the API. It is also a {@link User}, so it can be given to the login page.
 *
 * Make one with {@link Actor.admin}, {@link Actor.register} or {@link Actor.login}, or take the `admin` and `newActor`
 * fixtures.
 */
export class Actor implements User {
  private constructor(
    readonly request: APIRequestContext,
    readonly user: User,
    readonly token: string,
  ) {}

  /** Logs in an existing user */
  static async login(request: APIRequestContext, user: User): Promise<Actor> {
    const { token } = await callRPC<{ token: string }>(request, "users.v1.LoginService/Login", {
      username: user.name,
      password: user.password,
    });

    return new Actor(request, user, token);
  }

  /** Logs in the admin the server is initialized with */
  static admin(request: APIRequestContext): Promise<Actor> {
    return Actor.login(request, User.createAdmin());
  }

  /** Signs up a new random user and logs it in. The admin gives it the roles, when any are asked for */
  static async register(request: APIRequestContext, options: { roles?: string[] } = {}): Promise<Actor> {
    const user = User.createRandom();
    await callRPC(request, "users.v1.UserService/Create", { username: user.name, password: user.password });

    if (options.roles) {
      const admin = await Actor.admin(request);
      await admin.call("users.v1.UserService/SetRoles", { id: await admin.userId(user.name), roles: options.roles });
    }

    // Logged in only now, as the roles are part of the token
    return Actor.login(request, user);
  }

  get name(): string {
    return this.user.name;
  }

  get password(): string {
    return this.user.password;
  }

  /** Calls a ConnectRPC method as this user, failing the test when the server refuses it */
  call<T>(method: string, body: object = {}): Promise<T> {
    return callRPC<T>(this.request, method, body, this.token);
  }

  /** Calls a ConnectRPC method as this user, and returns the response also when the server refuses it */
  send(method: string, body: object = {}): Promise<APIResponse> {
    return sendRPC(this.request, method, body, this.token);
  }

  /** Uploads a shared asset */
  async upload(path: string, data: Buffer): Promise<void> {
    const response = await this.request.post(`/api/assets/upload?path=${encodeURIComponent(path)}`, {
      headers: { Authorization: `Bearer ${this.token}` },
      data,
    });
    expect(response.ok(), `upload ${path}: ${await response.text()}`).toBeTruthy();
  }

  /** The ID of the user with the given name. Only an admin may look it up */
  async userId(name: string): Promise<string> {
    const { users } = await this.call<{ users: { id: string; name: string }[] }>("users.v1.UserService/List");
    const found = users.find((user) => user.name === name);
    expect(found, `user ${name}`).toBeDefined();

    return found!.id;
  }
}
