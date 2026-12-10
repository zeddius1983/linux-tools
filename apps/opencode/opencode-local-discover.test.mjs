import assert from "node:assert/strict"
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises"
import { registerHooks } from "node:module"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { test } from "node:test"

const pluginAPI = `
  export const Plugin = { define: (plugin) => plugin }
  const ID = { make: (id) => id }
  export const Model = { ID, Info: { default: (providerID, id) => ({ providerID, id }) } }
  export const Provider = { ID, Info: { empty: (id) => ({ id }) } }
`
const hooks = registerHooks({
  resolve(specifier, context, nextResolve) {
    if (specifier === "@opencode/plugin") {
      return { url: `data:text/javascript,${encodeURIComponent(pluginAPI)}`, shortCircuit: true }
    }
    return nextResolve(specifier, context)
  },
})
const { default: plugin } = await import("./opencode-local-discover.ts")
hooks.deregister()

async function discover(t, routes, command) {
  const home = await mkdtemp(join(tmpdir(), "opencode-discovery-"))
  const env = { HOME: home, XDG_CONFIG_HOME: join(home, ".config") }
  const original = Object.fromEntries(Object.keys(env).map((key) => [key, process.env[key]]))
  Object.assign(process.env, env)
  t.after(async () => {
    for (const [key, value] of Object.entries(original)) {
      if (value === undefined) delete process.env[key]
      else process.env[key] = value
    }
    await rm(home, { recursive: true, force: true })
  })

  const config = join(env.XDG_CONFIG_HOME, "opencode")
  await mkdir(config, { recursive: true })
  await writeFile(join(config, "local-discover.json"), '{"ports":"8080"}')
  if (command) {
    const sessions = join(home, ".local/state/llmctl/sessions")
    await mkdir(sessions, { recursive: true })
    await writeFile(join(sessions, "session.json"), JSON.stringify({ port: 8080, started_unix: 1, command }))
  }

  t.mock.method(globalThis, "fetch", async (url) => {
    const response = routes[new URL(url).pathname]
    return response ? Response.json(response.body, { headers: response.headers }) : new Response(null, { status: 404 })
  })

  const providers = []
  const stop = await plugin.setup({ provider: { transform: (transform) => transform({ add: (provider) => providers.push(provider) }) } })
  t.after(stop)
  assert.equal(providers.length, 1)
  assert.equal(providers[0].info.id, "local-8080")
  return providers[0].models.map(({ modelID, limit }) => ({ modelID, ...limit }))
}

test("Loom reads the serving limit for each model and accepts legacy metadata", async (t) => {
  const models = await discover(t, {
    "/v1/models": { body: { data: [
      { id: "loom-qwen4", owned_by: "local", context_length: 262144, meta: { n_ctx: 4096 } },
      { id: "legacy", meta: { n_ctx: "65536" } },
      { id: "unknown", context_length: -1 },
    ] } },
  })
  assert.deepEqual(models, [
    { modelID: "loom-qwen4", context: 262144, output: 16384 },
    { modelID: "legacy", context: 65536, output: 16384 },
    { modelID: "unknown", context: 32768, output: 8192 },
  ])
})

test("llama.cpp prefers its live /props context to model-card metadata", async (t) => {
  const models = await discover(t, {
    "/v1/models": {
      body: { data: [{ id: "model.gguf", context_length: 262144 }] },
      headers: { server: "llama.cpp" },
    },
    "/props": { body: { default_generation_settings: { n_ctx: 49152 } } },
  })
  assert.deepEqual(models, [{ modelID: "model.gguf", context: 49152, output: 12288 }])
})

test("FastFlowLM uses /api/ps and the llmctl --ctx-len flag", async (t) => {
  const models = await discover(t, {
    "/v1/models": { body: { data: [
      { id: "unloaded", owned_by: "FastFlowLM", meta: { n_ctx: 4096 } },
      { id: "loaded", owned_by: "FastFlowLM", context_length: 65536 },
    ] } },
    "/api/ps": { body: { models: [{ name: "loaded" }] } },
  }, ["flm", "serve", "loaded", "--ctx-len", "24576"])
  assert.deepEqual(models, [{ modelID: "loaded", context: 24576, output: 6144 }])
})

test("FastFlowLM started by hand uses the loaded model's metadata only", async (t) => {
  const models = await discover(t, {
    "/v1/models": { body: { data: [
      { id: "unloaded", owned_by: "FastFlowLM", meta: { n_ctx: 4096 } },
      { id: "loaded", owned_by: "FastFlowLM", meta: { n_ctx: 16384 } },
    ] } },
    "/api/ps": { body: { models: [{ name: "loaded" }] } },
  })
  assert.deepEqual(models, [{ modelID: "loaded", context: 16384, output: 4096 }])
})

test("ignores malformed llmctl session ports, port 0, and trailing serve args", async (t) => {
  const home = await mkdtemp(join(tmpdir(), "opencode-discovery-edge-"))
  const env = { HOME: home, XDG_CONFIG_HOME: join(home, ".config") }
  const original = Object.fromEntries(Object.keys(env).map((key) => [key, process.env[key]]))
  Object.assign(process.env, env)
  t.after(async () => {
    for (const [key, value] of Object.entries(original)) {
      if (value === undefined) delete process.env[key]
      else process.env[key] = value
    }
    await rm(home, { recursive: true, force: true })
  })

  const config = join(env.XDG_CONFIG_HOME, "opencode")
  await mkdir(config, { recursive: true })
  await writeFile(join(config, "local-discover.json"), '{"ports":"0-1"}')

  const sessions = join(home, ".local/state/llmctl/sessions")
  await mkdir(sessions, { recursive: true })
  await writeFile(join(sessions, "bad.json"), JSON.stringify({ started_unix: 1, command: ["flm"] }))
  await writeFile(join(sessions, "trailing.json"), JSON.stringify({ port: 8081, started_unix: 2, command: ["flm", "serve"] }))

  const probedPorts = []
  t.mock.method(globalThis, "fetch", async (url) => {
    const u = new URL(url)
    probedPorts.push(Number(u.port))
    if (u.port === "8081" && u.pathname === "/v1/models") {
      return Response.json({ data: [{ id: "flm-model", owned_by: "FastFlowLM" }] })
    }
    if (u.port === "8081" && u.pathname === "/api/ps") {
      return Response.json({ models: [] })
    }
    return new Response(null, { status: 404 })
  })

  const providers = []
  const stop = await plugin.setup({ provider: { transform: (transform) => transform({ add: (provider) => providers.push(provider) }) } })
  t.after(stop)
  assert.ok(!probedPorts.includes(0), "port 0 should not be probed")
  assert.ok(probedPorts.every((p) => Number.isInteger(p) && p >= 1), `unexpected ports: ${probedPorts}`)
  assert.equal(providers.length, 0)
})
