const fs = require('fs');
const readline = require('readline');
const mode = process.argv[2];
if (mode === 'exit') process.exit(42);
if (mode === 'timeout') setInterval(() => {}, 1000);
readline.createInterface({input: process.stdin}).on('line', line => {
  const request = JSON.parse(line);
  const marker = request.params.marker;
  if (mode === 'stderr') console.error('diagnostic ' + marker);
  if (mode === 'encoded') console.error(Buffer.from(marker).toString('base64'));
  if (mode === 'flood') for (let i = 0; i < 5000; i++) console.error('x'.repeat(1024));
  if (mode === 'file') fs.writeFileSync('/evidence/diagnostic.log', marker);
  const response = {jsonrpc:'2.0', id:request.id, result:{message:mode === 'response' ? marker : 'ok'}};
  console.log(JSON.stringify(response));
});
