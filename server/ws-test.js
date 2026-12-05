const args = process.argv.slice(2);

function getRandomInt(min, max) {
  min = Math.ceil(min);
  max = Math.floor(max);
  return Math.floor(Math.random() * (max - min + 1)) + min;
}

async function main() {
    var new_lobby = await fetch('http://localhost:1337/lobbies/new').then(res => res.json());

    var ws = new WebSocket(new_lobby.ws_url);

    ws.onmessage = (ev) => {
        console.log(ev.data);
    };

    ws.onclose = (ev) => {
        console.log(ev);
    };

    if (args.includes("send")) {
        setTimeout(() => {
            var payload = 
                `{
            "event_type": "placement_request",
            "location": {
                "x": ${getRandomInt(0, 10)},
                "y": ${getRandomInt(0, 10)}
            },
            "type": {
              "connections": {
                "0": {
                  "is_female": true,
                  "is_connected": true
                },
                "1": {
                  "is_female": true,
                  "is_connected": true
                },
                "2": {
                  "is_female": true,
                  "is_connected": true
                },
                "3": {
                  "is_female": true,
                  "is_connected": true
                }
              }
            }
        }`;
        console.log(payload);

        ws.send(payload);
        }, 10);
    }
}

main();
