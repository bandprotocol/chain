FROM golang:1.26.12-bookworm

WORKDIR /chain
COPY . /chain

COPY docker-config/run.sh .

RUN make install && make faucet

CMD ["bandd", "start", "--rpc.laddr", "tcp://0.0.0.0:26657"]
