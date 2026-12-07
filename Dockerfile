FROM golang:1.25.14-bookworm

WORKDIR /chain
COPY . /chain

RUN make install

CMD ["bandd", "start", "--rpc.laddr", "tcp://0.0.0.0:26657"]
