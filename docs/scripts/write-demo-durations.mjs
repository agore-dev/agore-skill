import { readdir, readFile, writeFile } from 'node:fs/promises';

const demosDirectory = new URL('../public/demos/', import.meta.url);
const outputFile = new URL('../lib/demo-durations.json', import.meta.url);

function skipSubBlocks(bytes, offset) {
  while (offset < bytes.length) {
    const size = bytes[offset];
    offset += 1;
    if (size === 0) return offset;
    offset += size;
  }
  throw new Error('Unexpected end of GIF data blocks');
}

function readGifDuration(bytes) {
  if (bytes.length < 14 || bytes.subarray(0, 3).toString('ascii') !== 'GIF') {
    throw new Error('Invalid GIF header');
  }

  const globalPacked = bytes[10];
  let offset = 13;
  if (globalPacked & 0x80) offset += 3 * 2 ** ((globalPacked & 0x07) + 1);

  let duration = 0;
  while (offset < bytes.length) {
    const marker = bytes[offset];
    if (marker === 0x3b) break;

    if (marker === 0x21) {
      const label = bytes[offset + 1];
      if (label === 0xf9 && bytes[offset + 2] === 4) {
        duration += (bytes[offset + 4] | (bytes[offset + 5] << 8)) * 10;
      }
      offset = skipSubBlocks(bytes, offset + 2);
      continue;
    }

    if (marker === 0x2c) {
      const localPacked = bytes[offset + 9];
      offset += 10;
      if (localPacked & 0x80) offset += 3 * 2 ** ((localPacked & 0x07) + 1);
      offset = skipSubBlocks(bytes, offset + 1);
      continue;
    }

    throw new Error(`Unsupported GIF block 0x${marker.toString(16)} at ${offset}`);
  }

  return duration;
}

const files = (await readdir(demosDirectory)).filter((file) => file.endsWith('.gif')).sort();
const durations = {};

for (const file of files) {
  const bytes = await readFile(new URL(file, demosDirectory));
  durations[file.replace(/\.gif$/, '')] = readGifDuration(bytes);
}

await writeFile(outputFile, `${JSON.stringify(durations, null, 2)}\n`);
console.log(`[demos] wrote durations for ${files.length} GIF recordings`);
