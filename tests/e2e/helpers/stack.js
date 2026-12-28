import { execFile } from "node:child_process";
import { promisify } from "node:util";

const execute = promisify(execFile);
const { E2E_INSTANCE } = process.env;

export const container = (service) => `${E2E_INSTANCE}-${service}-1`;

export async function docker(...args) {
  const { stdout } = await execute("docker", args);
  return stdout.trimEnd();
}

// Runs a Bash command in a container of the instance.
export const inside = (service, command) => docker("exec", container(service), "bash", "-c", command);

export const compose = (...args) => docker("compose", "--project-directory", process.env.E2E_DIRECTORY, ...args);

// The website that the remote browser visits.
export const site = "http://site.test";
