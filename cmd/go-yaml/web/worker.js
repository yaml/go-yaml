importScripts(`./wasm_exec.js?v=${__BUILD_ID__}`);
let ready;
const initialized = new Promise(resolve => {ready = resolve;});
// Go announces readiness before accepting processing requests.
const send = self.postMessage.bind(self);
self.postMessage = message => {if (message.ready) ready(); send(message);};
self.onmessage = async ({data}) => {
  if (data.module) {
    try {
      const go = new Go();
      const instance = await WebAssembly.instantiate(data.module, go.importObject);
      go.run(instance).catch(error => send({error: String(error), text: ''}));
    } catch (error) {send({error: String(error), text: ''});}
    return;
  }
  await initialized;
  try {send(self.processYAML(data.input, data.args));}
  catch (error) {send({error: String(error), text: ''});}
};
