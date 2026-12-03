import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { stripTypeScriptTypes } from 'node:module';

const readSource = (name) => readFileSync(new URL(name, import.meta.url), 'utf8');
// Use the pinned validator and its actual record helper, with debug logging stubbed.
const coerce = readSource('openclaw-record-coerce.ts').replace(/^export /gm, '');
const validator = readSource('openclaw-embedding-vectors.ts').replace(/^import .*;\n|^export /gm, '');
const source = stripTypeScriptTypes(`${coerce}\n${validator}`);
const readEmbeddingVectors = new Function('debugEmbeddingsLog', `${source}\nreturn readEmbeddingVectors;`)(() => {});

const [directory, mode] = process.argv.slice(2);
assert.ok(['fixed', 'unfixed'].includes(mode));
const indexMessage = 'missing index at position 0 (mixed indexed and positional entries)';
for (const size of [1, 2, 3, 5]) {
  const { data } = JSON.parse(readSource(`${directory}/${size}.json`));
  const wanted = Array.from({ length: size }, (_, i) => [i + 0.125, -0.5]);
  const fixed = mode === 'fixed';
  for (const [i, entry] of data.entries()) {
    assert.equal(Object.hasOwn(entry, 'index'), fixed || i > 0);
    assert.equal(entry.index, fixed || i > 0 ? i : undefined);
  }
  const indices = data.map((item) => item.index ?? '<missing>');
  const validate = () => readEmbeddingVectors(data, size, 'Magpie fixture');
  if (fixed || size === 1) {
    assert.deepEqual(validate(), wanted);
    console.log(`${size} input(s) ${JSON.stringify(indices)}: OpenClaw accepted`);
  } else {
    assert.throws(validate, {
      code: 'INVALID_EMBEDDING_RESPONSE',
      message: `Magpie fixture: ${indexMessage}`,
    });
    console.log(`${size} input(s) ${JSON.stringify(indices)}: OpenClaw rejected (${indexMessage})`);
  }
}
