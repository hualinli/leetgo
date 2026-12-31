import { expect, it } from 'vitest'
import { checkProblemBodySize } from './problem-mutations'

it('limits the encoded JSON body including escapes and multibyte text', () => {
  const max = 4 * 1024 * 1024
  expect(() => checkProblemBodySize('a'.repeat(max - 2))).not.toThrow()
  expect(() => checkProblemBodySize('界'.repeat(Math.ceil(max / 3)))).toThrow(/4 MiB/)
  expect(() => checkProblemBodySize('\n'.repeat(max / 2))).toThrow(/4 MiB/)
})
