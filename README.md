# systemd-networkd-yaml

systemd-networkdの設定ファイル群を単一のyamlファイルから生成するツールです。

## 使い方

```text
# /etc/systemd/network/ との差分表示
networkctl-yaml diff [YAMLファイル]

# YAMLファイルを適用 (--syncで元々のファイルを削除してから展開)
networkctl-yaml apply --sync [YAMLファイル]

# restartを忘れずに
systemctl restart systemd-networkd
```

## YAMLフォーマット

ファイル名をルートとして、セクションと設定値を続けて書きます。
基本的には同一構造を取りますが、systemd-networkdでは設定値を複数回指定することが可能なため、
yamlでは設定値にリストを用いて表現します。

```yaml
10-br0.netdev:
  NetDev:
    Name: br0
    Kind: brid
10-br0.network:
  Match:
    Name: br0
  Network:
    Address:
      - 192.168.1.1/24
20-eth0.network:
  Match:
    Name: eth0
  Network:
    Bridge: br0
```
