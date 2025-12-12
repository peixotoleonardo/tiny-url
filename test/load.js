import http from "k6/http";
import { check, sleep } from "k6";

export let options = {
  vus: 100,             // 10 usuários virtuais
  duration: "30s",     // executa por 30 segundos
};

function randomUrl() {
  const id = Math.random().toString(36).substring(2, 10);
  return `http://example.com/${id}`;
}

export default function () {
  const payload = JSON.stringify({
    url: randomUrl(),
  });

  const params = {
    headers: {
      "Content-Type": "application/json",
    },
  };

  let res = http.post("http://localhost:9001/", payload, params);

  check(res, {
    "status 200": (r) => r.status === 200,
  });
}
