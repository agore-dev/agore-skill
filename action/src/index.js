import * as core from '@actions/core';
import { runAction } from './action.js';

async function main() {
  try {
    await runAction({
      log: (line) => core.info(line),
      setOutput: (name, value) => core.setOutput(name, value),
    });
  } catch (error) {
    core.setFailed(error instanceof Error ? error.message : String(error));
  }
}

main();
