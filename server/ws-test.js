async function main() {
    var new_lobby = await fetch('http://localhost:1337/lobbies/new').then(res => res.json());

    var ws = new WebSocket(new_lobby.ws_url);

    ws.onmessage = (ev) => {
        console.log(JSON.parse(ev.data));
    };

    ws.onclose = (ev) => {
        console.log(ev);
    };
}

main();
