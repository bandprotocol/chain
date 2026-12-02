vcl 4.0;

backend rest {
  .host = "query-node";
  .port = "1317";
}

backend bandsv {
  .host = "query-node";
  .port = "8080";
}

backend hasura {
  .host = "graphql-engine";
  .port = "8080";
}

backend faucet {
  .host = "bandchain-faucet";
  .port = "5005";
}

sub vcl_recv {
  if (req.method == "OPTIONS") {
    return (synth(200));
  }

  if (req.url ~ "^/bandsv/") {
    set req.url = regsub(req.url, "^/bandsv", "/");
    set req.backend_hint = bandsv;
  } else if (req.url ~ "^/rest/") {
    set req.url = regsub(req.url, "^/rest/", "/");
    set req.backend_hint = rest;
    if (req.url ~ "^/auth/accounts/") {
      return (pass);
    }
  } else if (req.url ~ "^/faucet/"){
    set req.url = regsub(req.url, "^/faucet/", "/");
    set req.backend_hint = faucet;
  } else {
    if (req.url !~ "^/v1/graphql(\?.*)?$") {
      return (synth(404));
    }
    set req.backend_hint = hasura;
    if (req.http.upgrade ~ "(?i)websocket") {
      return (pipe);
    }
  }
}

sub vcl_pipe {
  if (req.http.upgrade) {
    set bereq.http.upgrade = req.http.upgrade;
    set bereq.http.connection = req.http.connection;
  }
}

sub vcl_backend_response {
  set beresp.ttl = 3s;
}

sub cors {
  if (req.url ~ "/") {
    set resp.http.Access-Control-Allow-Origin = "*";
    set resp.http.Access-Control-Allow-Methods = "GET, OPTIONS, POST, PATCH, PUT, DELETE";
    set resp.http.Access-Control-Allow-Headers = "Origin, Accept, Content-Type, X-Requested-With, X-CSRF-Token";
  }
}

sub vcl_synth {
  call cors;
}

sub vcl_deliver {
  call cors;
}
