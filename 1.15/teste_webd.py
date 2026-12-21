# Self-check for the format-word parser: python teste_webd.py
import webd
webd.CFG.update(webd.PADRAO)  # factory settings, whatever config.json says

def spec(txt):
    s, erros = webd.montar(txt.split())
    assert not erros, (txt, erros)
    return s

s = spec("")
assert (s["tipo"], s["ext"]) == ("video", "mp4")
s = spec("1080p mkv av1 60fps")
assert (s["altura"], s["ext"], s["codec"], s["fps"]) == (1080, "mkv", "av01", "[fps>=50]")
s = spec("mp3 320k +capa")
assert (s["tipo"], s["ext"], s["abr"]) == ("audio", "mp3", "320k") and "+capa" in s["mods"]
assert spec("ogg")["ext"] == "ogg" and webd.AUD_YT["ogg"] == "vorbis"
assert spec("wma")["tipo"] == "audio"
assert spec("audio")["ext"] is None
assert spec("128k")["ext"] == "mp3"
s = spec("tr txt")
assert (s["tipo"], s["trf"], s["com_video"]) == ("tr", "txt", False)
assert spec("transcrição 720")["com_video"]
assert spec("thumb png")["ext"] == "png"
assert spec("srt")["tipo"] == "legenda"
assert spec("info")["tipo"] == "info"
s = spec("galeria cbz 10 chrome")
assert (s["tipo"], s["n"], s["nav"]) == ("galeria", 10, "chrome") and "cbz" in s["mods"]
assert spec("ts")["ext"] == "ts"
_, erros = webd.montar(["mp33"])
assert erros and "mp3" in erros[0]

# command line shape
cmd, conv = webd.cmd_ytdlp(spec("wma 128k"), "https://x", "C:/tmp")
assert conv[0] == "wma" and "-x" not in cmd
cmd, conv = webd.cmd_ytdlp(spec("ogg"), "https://x", "C:/tmp")
assert conv is None and cmd[cmd.index("--audio-format") + 1] == "vorbis"
cmd, _ = webd.cmd_ytdlp(spec("4k webm"), "https://x", "C:/tmp")
assert cmd[cmd.index("-f") + 1].startswith("bv[height<=2160][ext=webm]")
print("ok")

# bugs found in the 1.14 review
assert webd._eh_url("youtu.be/abc") and webd._eh_url("https://x.com/a")
assert not webd._eh_url("mp3") and not webd._eh_url("1080")
assert webd.montar(["zip"])[1] and webd.montar(["mp3", "10"])[1]
assert not webd.montar(["galeria", "zip", "10"])[1]
s, _ = webd.montar(["mp3"], "251")
cmd, _ = webd.cmd_ytdlp(s, "https://x", "C:/tmp")
assert cmd[cmd.index("-f") + 1] == "251"
cmd, _ = webd.cmd_ytdlp(spec("flv"), "https://x", "C:/tmp")
assert "-S" in cmd
assert webd.BIN == webd.ROOT / "bin"
print("ok 2")

# settings: hand edits that make no sense go back to the factory value; settings reach the command
webd.salvar_config = lambda: None
webd.CFG.update(partes_paralelas="muito", lingua="fr", modo_rapido="sim", video_padrao="xyz")
webd.arrumar_config()
assert (webd.CFG["partes_paralelas"], webd.CFG["lingua"], webd.CFG["modo_rapido"]) == (4, "pt", True)
assert spec("")["ext"] == "mp4"
webd.CFG.update(navegador_cookies="firefox", tirar_patrocinio=True, video_padrao="mkv", modo_rapido=False)
s = spec("")
assert s["nav"] == "firefox" and "sem-patrocinio" in s["mods"] and s["ext"] == "mkv"
cmd, _ = webd.cmd_ytdlp(s, "https://x", "C:/tmp")
assert "--no-js-runtimes" not in cmd and "--sponsorblock-remove" in cmd and "firefox" in cmd
cmd, _ = webd.cmd_ytdlp(spec("mp3"), "https://x", "C:/tmp", info="i.json", rapido=True)
assert cmd[-2:] == ["--load-info-json", "i.json"] and "--no-js-runtimes" in cmd and "--embed-thumbnail" in cmd
webd.CFG.update(webd.PADRAO)
print("ok 3")
