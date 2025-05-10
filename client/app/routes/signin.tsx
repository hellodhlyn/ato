import { useState } from "react";
import { useNavigate, type MetaArgs } from "react-router";
import { startAuthentication, startRegistration } from "@simplewebauthn/browser";
import { getAuthChallenge, loginUser, registerUser } from "~/components/api/api.client";

export function meta({}: MetaArgs) {
  return [
    { title: "Sign in | ATO" },
  ];
}

export default function SignIn() {
  const [error, setError] = useState<string | null>(null);
  const [registrationChallenge, setRegistrationChallenge] = useState<any>(null);

  const navigate = useNavigate();

  const handleAuthentication = async () => {
    setError(null);
    try {
      const authChallenge = await getAuthChallenge();
      if (authChallenge.registrationOptions) {
        setRegistrationChallenge(authChallenge);
      } else if (authChallenge.loginOptions) {
        handleLogin(authChallenge);
      }
    } catch (err) {
      setError("Failed to sign in: " + (err as Error).message);
    }
  };

  const handleRegistration = async () => {
    if (!registrationChallenge) {
      return;
    }

    const { registrationOptions, challenge } = registrationChallenge;
    const registrationResponse = await startRegistration(registrationOptions.publicKey);
    try {
      await registerUser(challenge, registrationResponse);
      setRegistrationChallenge(null);
    } catch (err) {
      setError("Failed to register: " + (err as Error).message);
    }
  };

  const handleLogin = async ({ challenge, loginOptions }: { challenge: string, loginOptions: any }) => {
    const loginResponse = await startAuthentication(loginOptions.publicKey);
    try {
      await loginUser(challenge, loginResponse);
      navigate("/");
    } catch (err) {
      setError("Failed to login: " + (err as Error).message);
    }
  };

  return (
    <div className="flex h-screen w-screen items-center justify-center flex-col">
      <div className="py-4 text-center">
        <p className="text-4xl font-black font-stretch-extra-expanded">ATO</p>
        <p className="text-sm text-gray-500">Self-hosted location tracker</p>
      </div>
      <div className="w-full max-w-96 p-4 border border-gray-200 rounded-lg shadow-lg">
        <h1 className="text-2xl font-bold">Hello!</h1>
        {registrationChallenge ?
          <>
            <p className="my-2">It seems you are first time to use.<br />Please register your passkey to continue.</p>
            <button
              className="w-full p-2 rounded-md bg-neutral-900 hover:bg-neutral-600 text-white transition-colors cursor-pointer"
              onClick={handleRegistration}
            >
              Register
            </button>
          </> :
          <>
            <p className="my-2">Please sign in to use.</p>
            <button
              className="w-full p-2 rounded-md bg-neutral-900 hover:bg-neutral-600 text-white transition-colors cursor-pointer"
              onClick={handleAuthentication}
            >
              Try Passkey
            </button>
          </>
        }
        {error && <p className="mt-2 text-sm text-red-500">{error}</p>}
      </div>
    </div>
  );
}
