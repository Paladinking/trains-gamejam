const args = process.argv.slice(2);

function getRandomInt(min, max) {
  min = Math.ceil(min);
  max = Math.floor(max);
  return Math.floor(Math.random() * (max - min + 1)) + min;
}



async function main() {
    async function get_conn_string() {
        if (args.length > 0 && args[0].startsWith('w')) {
            return args[0];
        } else {
            var new_lobby = await fetch('http://localhost:1337/lobbies/new').then(res => res.json());
            return new_lobby.ws_url;
        }
    }
    var conn_str = await get_conn_string();
    console.log(`conn_str: ${conn_str}`);
    var ws = new WebSocket(conn_str);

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
