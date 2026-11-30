# PrintServer

O PrintServer transforma uma Raspberry Pi 3 em uma impressora USB compartilhada na rede local. Você liga uma impressora USB na Pi, e todos os celulares e computadores da rede passam a ver uma impressora chamada "PrintServer". A própria Pi converte o PDF, então nada precisa ser instalado nas máquinas que imprimem. Não há serviço na nuvem nem aplicativo de fabricante.

English: [README.md](README.md)

## Situação

Foi testado no papel com uma única impressora, uma Ricoh SP 310SFNw, no perfil PCL 5, com texto, gráficos vetoriais e imagens. Os outros perfis (PCL XL, PostScript, ESC/P e GDI) geram saída nos testes locais, mas nunca imprimiram em hardware real. Impressoras que só falam GDI ou outro protocolo host-based não funcionam com os filtros genéricos. Parte da família Ricoh SP 310 é assim, então confira o seu modelo antes de contar com isto.

## Como funciona

1. Uma impressora USB é conectada. Uma regra do udev inicia o `printserver-discover`, que lê o ID IEEE 1284 informado pela impressora, escolhe um perfil de impressão, registra a impressora em `/etc/printserver/printers.json` e cria uma fila CUPS chamada `ps-<serial>`.
2. O CUPS anuncia a fila por mDNS como "PrintServer", com os registros de AirPrint e Mopria que iPhone, Mac, Android, Windows e Linux procuram.
3. O cliente envia um PDF por IPP. O `printserver-fitpdf` reduz o PDF para dentro da área imprimível, e um filtro o converte para a linguagem da impressora.
4. O CUPS entrega o resultado ao `printserver-bridge` em `127.0.0.1:9100`, o único processo que escreve no dispositivo USB.

| Binário | Função |
|---|---|
| `printserver-portal` | Painel HTTPS na porta 443, mais um pequeno ajudante HTTP na porta 80 para o portal cativo. Cuida de login, Wi-Fi, teste de impressão, senhas, diagnóstico e reinícios. |
| `printserver-bridge` | Servidor TCP nas portas 9100 a 9199. Escreve direto em `/dev/printserver/by-serial/<serial>`. No modo com token, exige antes um handshake HMAC. |
| `printserver-discover` | Serviço pontual iniciado pelo udev quando uma impressora é conectada. |
| `printserver-helper` | Serviço root em um socket Unix, com uma lista fixa de ações permitidas, como reiniciar serviços ou trocar o modo de impressão. |
| `printserver-tool` | Comandos do primeiro boot e o `cups-sync`, que mantém as filas CUPS (nome, perfil e compartilhamento) de acordo com as impressoras conectadas. |

O portal e o bridge rodam como o usuário sem privilégios `printserver`. O helper, o watchdog, a descoberta USB e os serviços de boot e de rede rodam como root, porque mexem em systemd, rede e dispositivos.

## Configuração

### Primeiro boot

Grave a imagem, ligue a Pi e espere o boot. No primeiro boot ela:

- gera um identificador e define o hostname `printserver-XXXX.local`, onde `XXXX` são os quatro últimos caracteres do identificador (os mesmos que aparecem no nome do Wi-Fi);
- cria um certificado TLS autoassinado;
- define a senha inicial `printserver` para o painel e para o hotspot, e obriga a troca da senha no primeiro login;
- sobe um hotspot Wi-Fi chamado `PrintServer-XXXX`.

### Configurando pelo celular

1. Conecte-se à rede Wi-Fi `PrintServer-XXXX` com a senha `printserver`.
2. O portal cativo abre o painel em `https://printserver-XXXX.local`. Se não abrir, digite esse endereço no navegador.
3. Entre com `printserver` e escolha uma nova senha de pelo menos 8 caracteres.
4. Na tela de Wi-Fi, escolha a sua rede e informe as credenciais. Em redes corporativas 802.1X o certificado é opcional. A senha do hotspot continua `printserver` até você trocá-la nessa tela.
5. Quando a Pi entra na rede, o hotspot é desligado. Abra `https://printserver-XXXX.local` de novo, já na nova rede.

O nome `.local` funciona no hotspot e na rede final se o seu aparelho resolve nomes mDNS. Se não resolver, use o IP da Pi, que aparece na página Diagnostics. O painel está em inglês.

### Imprimindo

Por padrão a impressora aparece sozinha na rede, por cabo e por Wi-Fi. Escolha "PrintServer" na lista de impressoras do cliente e imprima um PDF. Para adicionar pelo endereço, o painel mostra a URL em **Printing > Printer driver**, no formato `http://printserver-XXXX.local:631/printers/ps-<serial>`.

Para esconder a impressora, abra **Printing > Show on network** e toque em **Turn off**. A fila deixa de ser compartilhada e some da lista. **Turn on** a traz de volta. Sem o arquivo marcador `discovery-off`, a descoberta fica ligada.

A porta 9100 não é anunciada. Ela espera dados já na linguagem da impressora, então um PDF enviado para lá sairia como lixo. Continua aberta para sistemas que já enviam trabalhos crus.

A impressora pode levar alguns segundos para acordar. Os trabalhos enviados nesse intervalo saem depois, geralmente juntos.

## Perfis de impressão

A Pi lê o campo `CMD` do ID IEEE 1284 da impressora (por exemplo `PDL,PCL,PJL`) e usa as linguagens que ela diz aceitar. Se a impressora não informa nada, o nome do fabricante entra como palpite.

| Perfil | Filtro | Quando é usado |
|---|---|---|
| PCL 5 (default) | `printserver-gstopcl` (Ghostscript `ljet4`) | A impressora declara `PCL`. Cobre a maioria das impressoras laser. As páginas saem comprimidas e em 1 bit, e atendem texto, vetor e imagem. |
| PCL XL (faster, may fail with images) | `gstopxl` (Ghostscript) | Só quando é a única variante de PCL declarada pela impressora, ou quando escolhido à mão. |
| PostScript | `rastertops` | A impressora fala PostScript. |
| ESC/P | `rastertoepson` | Epson e compatíveis. |
| GDI | `rastertosag-gdi` | Samsung GDI. |

Se a escolha automática não funcionar, abra **Printing > Printer driver**, escolha outro perfil e toque em **Save**. A fila é recriada na hora, e nada muda na máquina que envia o PDF.

O PCL XL é mais rápido, mas o Ghostscript manda imagens em 8 bits, e uma Ricoh SP 310 descarta a página inteira, sem avisar, quando recebe uma. Por isso ele não é o padrão.

### Velocidade

Uma Ricoh SP 310 gasta cerca de 19 ms em cada linha de raster que não esteja em branco, seja qual for o conteúdo da linha. Uma página de texto leva alguns segundos. Uma página que ocupa todas as linhas, como uma moldura de borda a borda, leva cerca de um minuto. As linhas em branco são puladas.

### Margens e escala

A área imprimível é de 6,35 mm (0,25") em todos os lados e é definida apenas nos arquivos PPD. Todo PDF é reduzido para caber nela pelo `printserver-fitpdf`, que substitui o `pdftopdf` do CUPS por meio do `mime/printserver.convs`. O motivo é que o `pdftopdf` só reduz com `print-scaling=fit`. Com `auto`, que é o padrão do IPP, ou sem opção nenhuma, ele deixa o conteúdo passar como está, e o que estiver perto da borda cai onde a impressora não imprime. Na Ricoh o limite físico de baixo é de cerca de 5,5 mm, e uma moldura de página inteira saía cortada.

O custo é uma página cerca de 6% menor. Se o cliente pedir `print-scaling=none` (tamanho real) ou `fill`, a escolha dele é respeitada. A resolução padrão é 300 dpi, e 600 e 1200 dpi continuam disponíveis.

### Impressão aberta e modo com token

Por padrão, qualquer máquina da rede pode imprimir. Cada endereço pode enviar até 60 trabalhos por minuto (defina `PRINTBRIDGE_MAX_PER_MIN` no ambiente do `printserver-bridge` para mudar) e cada trabalho pode ter até 64 MiB (`PRINTBRIDGE_MAX_JOB`, com teto de 256 MiB).

O modo com token é opcional. No painel, abra **Printing** e ative **Token required** (o padrão é **Open**). Ele protege a porta 9100: quem envia precisa mandar antes um handshake de 60 bytes, formado pelo magic `CPJ1`, um nonce, um timestamp e um HMAC-SHA256 sobre eles com o segredo compartilhado. Só ative se o sistema que imprime souber enviar esse handshake, senão os trabalhos dele param. O segredo é gerado na Pi no primeiro boot, fica em `/var/lib/printserver/credentials/bridge-token` e pode ser copiado no painel por quem estiver logado. Cada equipamento tem o seu. A fila CUPS da própria Pi é isenta, e as filas IPP continuam abertas mesmo com o token ativo. Para fechá-las, desligue **Show on network** e configure as impressoras à mão.

## Recuperação

Se o acesso for perdido:

- O watchdog roda a cada 30 segundos. Se a Pi estiver como cliente Wi-Fi e ficar dois minutos sem um IP válido, ela volta para o hotspot.
- Coloque o cartão SD em um computador, crie um arquivo vazio chamado `reset-hotspot` na partição de boot e devolva o cartão à Pi. No próximo boot ela volta ao hotspot. A senha do Wi-Fi não muda, então, se você definiu uma nova no painel, continue usando essa.
- Não há SSH para o operador. Recupere o acesso pelo cartão SD ou pelo painel. O SSH na porta Ethernet fica reservado ao suporte técnico e exige chave pública: a imagem é selada sem login por senha e sem chaves de acesso, e as chaves de host do SSH são geradas de novo no primeiro boot.

## Instalação

Um pacote `.deb` para o Raspberry Pi OS Lite de 64 bits (a imagem testada é baseada no Debian 13):

```
sudo apt install ./printserver_<versao>_arm64.deb
sudo reboot
```

O pacote cria o usuário do serviço, habilita os units do systemd e mascara os serviços `hostapd` e `dnsmasq` da distribuição, para que não disputem com os deste projeto. Ele depende de `cups`, `cups-filters` e `ghostscript`. O primeiro boot termina a configuração. O pacote nunca traz o `printers.json`, que é estado da máquina, então uma atualização não mexe nas impressoras já pareadas.

## Compilação

São necessários Go 1.26 ou mais novo e `dpkg-deb`.

```
make all        # binários arm64 em dist/bin/arm64
make deb        # pacote Debian em dist/pkg
make test       # go test ./...
make ci-scan    # varredura simples do código em busca de arquivos soltos e segredos
```

## Segurança

- Senha por equipamento, com troca obrigatória no primeiro login, guardada como hash Argon2id.
- Tokens CSRF de duplo envio em todos os formulários.
- No máximo 10 senhas erradas por minuto por IP no login, limites nas ações do painel e 60 trabalhos por minuto por IP no bridge.
- Cabeçalhos HSTS, CSP, X-Frame-Options, X-Content-Type-Options, Referrer-Policy e Permissions-Policy, e nenhum cabeçalho `Server`.
- Cookie de sessão com `HttpOnly`, `Secure` e `SameSite=Strict`.
- O DNS do hotspot responde só por `printserver.local`, `printserver-XXXX.local`, `printserver` e pelas sondas do portal cativo. Qualquer outro nome recebe REFUSED.
- O SSH é bloqueado na interface do hotspot e limitado à Ethernet.
- O portal e o bridge rodam como `printserver`, com `ProtectSystem=strict`, `NoNewPrivileges` e capacidades mínimas. O helper, o watchdog, a descoberta USB e os serviços de boot e de rede rodam como root com escopo limitado, e o serviço do primeiro boot não recebe esse endurecimento.
- O helper root executa uma lista fixa de comandos, sem shell, em um socket restrito ao grupo `printserver`.
- No primeiro boot as chaves SSH que vêm na imagem são descartadas e geradas de novo, e o `user-data` do cloud-init deixado pelo `rpi-imager` é apagado.
- O `scripts/audit.sh` repete essas verificações em um equipamento em uso.

A impressão aberta é uma escolha deliberada: qualquer dispositivo que alcance a Pi pode imprimir. Se isso não for aceitável, ative o modo com token. O token só aparece para quem está logado, então a senha do painel continua sendo o ponto de proteção.

## Estrutura do repositório

```
cmd/       binários (portal, bridge, discover, helper, tool)
pkg/       pacotes compartilhados
scripts/   primeiro boot, rede, Wi-Fi, watchdog, recuperação, auditoria
systemd/   serviços e timers
config/    regras padrão do nftables
ppd/       perfis de driver instalados no CUPS da Pi
filter/    filtros do CUPS (escala do PDF, PDF para PCL 5)
mime/      conversão do CUPS que coloca o filtro de escala no lugar do pdftopdf
udev/      regras para impressoras USB
```

## Licença

MIT. Veja o arquivo `LICENSE`.
