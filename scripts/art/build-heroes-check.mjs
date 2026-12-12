import { hero } from './hlib.mjs'
import a from './heroes1.mjs'
import b from './heroes2.mjs'
export const HEROES = Object.fromEntries(Object.entries({ ...a, ...b }).map(([k, [title, n, name, fn]]) => [k, hero(title, n, name, fn())]))
