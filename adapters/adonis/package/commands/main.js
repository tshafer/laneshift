import { readFile } from 'node:fs/promises'

let commands

export async function getMetaData() {
  commands ??= JSON.parse(await readFile(new URL('./commands.json', import.meta.url), 'utf-8')).commands
  return commands
}

export async function getCommand(metaData) {
  const command = (await getMetaData()).find((c) => c.commandName === metaData.commandName)
  if (!command) return null
  return (await import(new URL(command.filePath, import.meta.url).href)).default
}
