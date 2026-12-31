extends Node

var words: Dictionary
var chinese: Translation
var font := SystemFont.new()
var fonts_seen := {}

func _enter_tree():
    font.font_names = PackedStringArray(["PingFang SC", "Microsoft YaHei", "Heiti SC", "Noto Sans CJK SC"])
    words = JSON.parse_string(FileAccess.get_file_as_string("res://echo_zh/words.json"))
    chinese = load("res://echo_zh/zh_CN.mo")
    TranslationServer.add_translation(chinese)
    TranslationServer.set_locale("zh_CN")
    TranslationServer.call_deferred("set_locale", "zh_CN")
    get_tree().node_added.connect(_attach)
    _visit(get_tree().root)

func _exit_tree():
    if chinese:
        TranslationServer.remove_translation(chinese)

func _visit(node: Node):
    _attach(node)
    for child in node.get_children():
        _visit(child)

func _attach(node: Node):
    if node is FoldableContainer and node.get_script() and node.get_script().resource_path.ends_with("/changelog.gd"):
        _localize_news.call_deferred(node)
    if node is Label and node.label_settings:
        _extend(node.label_settings.font)
    if node is Control:
        for key in [&"font", &"normal_font", &"bold_font", &"italics_font", &"bold_italics_font", &"title_font"]:
            if node.has_theme_font(key):
                _extend(node.get_theme_font(key))
    elif node is Label3D:
        _extend(node.font)

func _extend(base: Font):
    if base == null or base == font or fonts_seen.has(base.get_instance_id()):
        return
    fonts_seen[base.get_instance_id()] = true
    var list := base.fallbacks.duplicate()
    list.append(font)
    base.fallbacks = list

func count_words(displayed: String, key: String) -> int:
    if key.is_empty():
        key = "=" + displayed
    if TranslationServer.get_locale().begins_with("zh") and words.has(key):
        return int(words[key])
    return displayed.split(" ").size()

func _ready():
    var prefs = get_node("/root/Settings")
    var langs = prefs.get_language_options()
    var old_label = langs.find_key("zh_CN")
    if old_label != null:
        langs.erase(old_label)
    langs["简体中文"] = "zh_CN"
    var setting = prefs.settings["LANGUAGE"]
    setting.supported_values = langs
    setting.loaded_value = "zh_CN"
    setting.current_value = "zh_CN"
    TranslationServer.set_locale("zh_CN")

func _localize_news(panel):
    if not is_instance_valid(panel) or not TranslationServer.get_locale().begins_with("zh"):
        return
    panel.title = "1.0.7 版本更新"
    panel.rich_text_label.text = "🎉 1.0.7 更新说明\n\n本次小更新改善了游戏稳定性。\n\n· 修复字幕语言标识与所选语言偶尔不符的问题。\n· 修复 macOS 窗口模式的显示问题。\n· 反馈问题时会附上更多配置文件，方便我们更快找到原因。"
