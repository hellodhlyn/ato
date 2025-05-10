import type { AuthenticationResponseJSON, RegistrationResponseJSON } from "@simplewebauthn/browser";

const SERVER_HOST = import.meta.env.VITE_SERVER_HOST ?? "";
const ACCESS_TOKEN_KEY = "ato::accessToken";

export type ApiError = {
  httpStatus: number;
  message: string;
};

export async function getAuthChallenge() {
  const res = await fetch(`${SERVER_HOST}/auth/webauthn/challenge`);
  return res.json();
}

export async function registerUser(challenge: string, registrationResponse: RegistrationResponseJSON) {
  const res = await fetch(`${SERVER_HOST}/auth/webauthn/users`, {
    headers: { "Content-Type": "application/json" },
    method: "POST",
    body: JSON.stringify({ challenge, registrationResponse }),
  });
  if (res.status >= 400) {
    throw { httpStatus: res.status, message: res.statusText } satisfies ApiError;
  }
}

export async function loginUser(challenge: string, loginResponse: AuthenticationResponseJSON) {
  const res = await fetch(`${SERVER_HOST}/auth/webauthn/tokens`, {
    headers: { "Content-Type": "application/json" },
    method: "POST",
    body: JSON.stringify({ challenge, loginResponse }),
  });
  if (res.status >= 400) {
    throw { httpStatus: res.status, message: res.statusText } satisfies ApiError;
  }

  const { accessToken } = await res.json();
  localStorage.setItem(ACCESS_TOKEN_KEY, accessToken);
}

export async function makeRequest(path: string) {
  const accessToken = localStorage.getItem(ACCESS_TOKEN_KEY);
  if (!accessToken) {
    throw {
      httpStatus: 401,
      message: "Unauthorized",
    } satisfies ApiError;
  }

  const headers = {
    Authorization: `Bearer ${accessToken}`,
  };
  const res = await fetch(`${SERVER_HOST}${path}`, { headers });
  if (res.status === 401) {
    throw {
      httpStatus: 401,
      message: "Unauthorized",
    } satisfies ApiError;
  }
  return res.json();
}
