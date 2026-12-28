#!/usr/bin/env python3
"""汉化审计：找出 web/static 里还没进翻译表的英文，以及翻译表里已经失效的词条。

为什么要它：之前的做法是「用户截图 → 逐条补」，所以 app.js 里 34 个 <th>
从来没被覆盖过，报一个补一个。这个脚本把「漏了什么」变成可枚举的清单。

两类输出：
  missing  源码里有、翻译表没有 —— 必须补
  stale    翻译表里有、生产源码与代码内嵌数据里都找不到 —— 只有确认原文已消失的才该清理。
           动态文案（Go 拼的服务端提示、变量标签、发行版/工具目录）不在 app.js 里字面出现，
           但仍是运行时原文，必须继续算「在用」。上游把界面拆成多个 JS 模块以后只看三份文件
           会把这部分误报成失效，所以新鲜度检查扫全部生产源码与数据（不含测试/文档/运维脚本）。

用法：
  python3 ops/i18n/audit.py            # 报告，有 missing 时退出码 1
  python3 ops/i18n/audit.py --json     # 机器可读
  python3 ops/i18n/audit.py --strict   # stale 也算失败（发版前用）

注意：这里只覆盖**静态文本**（<th>、HTML 里的字面量）。服务端返回的句子和
模板拼出来的文本（`${a} of ${b}`）静态扫不到，那部分靠 ops/i18n/audit-dom.js
（Playwright 扫真实 DOM）。
"""
import argparse
import html as htmllib
import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
ZH = ROOT / 'ops/i18n/zh.json'
APP_JS = ROOT / 'web/static/app.js'
INDEX = ROOT / 'web/static/index.html'
FORK_UI = ROOT / 'web/static/fork-ui.js'
GEN_GO = ROOT / 'internal/autoinstall/generate.go'
MODELS_GO = ROOT / 'internal/models/models.go'

# DOM 实测在用清单（dev-only 静态审计看不到的运行时文案；文件缺失时为空）。
DOM_VERIFIED_FILE = Path(__file__).resolve().parent / 'dom-verified.json'
_RUNTIME_VERIFIED = set()
if DOM_VERIFIED_FILE.exists():
    _RUNTIME_VERIFIED = set(json.loads(DOM_VERIFIED_FILE.read_text(encoding='utf-8')).get('keys', []))

# 过滤规则放 audit-rules.json，与 audit-dom.js 共用一份。
# 以前两边各写一份，加白名单时只改了一边 —— LVM/ZFS/AlmaLinux 这些在静态侧排除了，
# DOM 侧还当成缺失往 LLM 送。
_RULES = json.loads((Path(__file__).resolve().parent / 'audit-rules.json').read_text(encoding='utf-8'))
ALLOW = set(_RULES['allow'])
NOISE = re.compile(_RULES['noise'])

HAS_LATIN = re.compile(r'[A-Za-z]')
HAS_CJK = re.compile(_RULES['cjk'])

FRAGMENTED = re.compile(r'\s[,.;:]\s|,\s*\.\s*$|:\s*,\s')


def strip_tags(s):
    # 必须解码实体：DOM 里看到的是 —— / <filename>，源码里写的是 &mdash; / &lt;。
    # 不解码的话，上游把字面字符改成实体（或反过来）就会被误判成「新增文案」，
    # 实际上翻译表里早就有对应 key。
    s = htmllib.unescape(s)
    return re.sub(r'\s+', ' ', re.sub(r'<[^>]+>', '', s)).strip()


def collect_th(path):
    """<th> 里的文本（这是最容易漏的一类）"""
    if not path.exists():
        return {}
    src = path.read_text(encoding='utf-8')
    out = {}
    for m in re.finditer(r'<th[^>]*>(.*?)</th>', src, re.S):
        # 去掉 ${sortIcon(...)} 这类模板片段，只留文字
        raw = re.sub(r'\$\{[^}]*\}', '', m.group(1))
        t = strip_tags(raw)
        if t:
            out.setdefault(t, path.name)
    return out


def collect_html_text(path):
    """index.html 里标签之间的文本（跳过 script/style/code/pre）"""
    if not path.exists():
        return {}
    src = path.read_text(encoding='utf-8')
    src = re.sub(r'<(script|style|pre|code)\b.*?</\1>', ' ', src, flags=re.S | re.I)
    out = {}
    for m in re.finditer(r'>([^<>{}]{3,200})<', src):
        t = strip_tags(m.group(1))
        if t:
            out.setdefault(t, path.name)
    return out


def collect_options(path):
    """<option> 的文本"""
    if not path.exists():
        return {}
    src = path.read_text(encoding='utf-8')
    out = {}
    for m in re.finditer(r'<option[^>]*>(.*?)</option>', src, re.S):
        t = strip_tags(m.group(1))
        if t:
            out.setdefault(t, path.name)
    return out


def collect_go_labels(path):
    """Go 里模板字段的 Label / Help / 选项文案。

    这是之前的盲区：autoinstall 模板的表单是按 generate.go 里的 Var 定义动态渲染的，
    文案全在 Go 源码里，扫 web/static 根本看不到。加字段不补词条就会漏成一片英文。
    只认这几个构造函数的第 2 个参数（Label 位），外加 opt() 的 label，误报可控。
    """
    if not path.exists():
        return {}
    src = path.read_text(encoding='utf-8')
    out = {}
    pats = [
        # text("name", "Label", ...) / numberVar / passwordVar / selectVar / selectVarHelp
        r'(?:text|numberVar|passwordVar|selectVar|selectVarHelp)\(\s*"[^"]*"\s*,\s*"((?:[^"\\]|\\.)*)"',
        # opt("value", "Label")
        r'opt\(\s*"[^"]*"\s*,\s*"((?:[^"\\]|\\.)*)"',
        # 裸结构体 {Name: "x", Label: "..."}
        r'Label:\s*"((?:[^"\\]|\\.)*)"',
        # Help: "..."
        r'Help:\s*"((?:[^"\\]|\\.)*)"',
    ]
    for p in pats:
        for m in re.finditer(p, src):
            t = m.group(1).replace('\\"', '"').strip()
            if t:
                out.setdefault(t, path.name)
    return out


ENUM_CONST = re.compile(r'^\t([A-Za-z][A-Za-z0-9_]*(?:State|Kind|Status|Mode)[A-Za-z0-9_]*)\s*=\s*"([^"]*)"', re.M)


def collect_enum_values(path):
    """后端状态/类型常量：徽章里显示的 ready / pending / deploy 就是这些值。

    app.js 会把它们直接塞进 <span class="badge">，源码里没有任何字面量，
    所以纯静态扫描永远看不见 —— 2026-11-05 磁盘镜像页那几个英文就是这么漏的。
    这些值只要后端加一个枚举，UI 上就多一处英文，所以必须在这里卡住。
    """
    out = {}
    if not path.exists():
        return out
    for m in ENUM_CONST.finditer(path.read_text(encoding='utf-8')):
        value = m.group(2).strip()
        if not value:
            continue
        out.setdefault(value, '%s:%s' % (path.name, m.group(1)))
    return out


def is_candidate(text):
    if not HAS_LATIN.search(text):
        return False
    if HAS_CJK.search(text):
        return False
    if text in ALLOW:
        return False
    if NOISE.match(text):
        return False
    if len(text) > 120:
        return False
    return True


# stale 新鲜度检查的生产语料：前端模块、Go 源码、模板与内嵌 JSON 配置。
# 测试里的示例、文档、运维脚本以及生成的 i18n.js / 词表自身都不算「界面会显示原文」。
_STALE_SKIP_PREFIXES = ('docs', 'website', 'ops', '.github', '.git', 'ui-tests', 'node_modules')
_STALE_EXTENSIONS = ('.go', '.json', '.tmpl', '.js', '.html', '.yaml', '.yml', '.sh', '.md', '.txt', '.cfg')
_STALE_MAX_FILE_BYTES = 1_500_000


def production_source_text(root=None):
    root = Path(root) if root is not None else ROOT
    chunks = []
    for path in root.rglob('*'):
        if not path.is_file():
            continue
        rel = path.relative_to(root).as_posix()
        if rel.startswith(_STALE_SKIP_PREFIXES):
            continue
        if rel in ('web/static/i18n.js', 'ops/i18n/zh.json'):
            continue
        if rel.endswith('_test.go') or rel.endswith('_test.py') or '/testdata/' in rel:
            continue
        if not rel.endswith(_STALE_EXTENSIONS):
            continue
        try:
            if path.stat().st_size > _STALE_MAX_FILE_BYTES:
                continue
            chunks.append(path.read_text(encoding='utf-8'))
        except (OSError, UnicodeError):
            continue
    return chr(10).join(chunks)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--json', action='store_true')
    ap.add_argument('--strict', action='store_true', help='stale 也算失败')
    args = ap.parse_args()

    zh = json.loads(ZH.read_text(encoding='utf-8'))

    found = {}
    for path in (APP_JS, FORK_UI, INDEX):
        for t, src in collect_th(path).items():
            found.setdefault(t, src)
    for path in (INDEX,):
        for t, src in collect_html_text(path).items():
            found.setdefault(t, src)
        for t, src in collect_options(path).items():
            found.setdefault(t, src)
    # 模板字段文案（generate.go 里的 Var 定义）
    for t, src in collect_go_labels(GEN_GO).items():
        found.setdefault(t, src)
    # 后端枚举值：徽章直接渲染的那些（ready / pending / deploy …）
    enums = collect_enum_values(MODELS_GO)
    for t, src in enums.items():
        found.setdefault(t, src)

    missing, fragmented = [], []
    for t in found:
        if not is_candidate(t) or t in zh:
            continue
        (fragmented if FRAGMENTED.search(t) else missing).append(t)
    missing.sort()
    fragmented.sort()

    # stale：翻译表里有，但界面静态扫描、生产源码/内嵌数据和 DOM 实测里都找不到的。
    # 仍然只对「像静态文案的 key」做判断，纯技术标识/变量模板不参与。
    # 原文可能出现在 app.js / fork-ui.js / index.html 之外：后端 Go 提示、模板字段标签、
    # 发行版目录与工具目录都是动态渲染的真实文案。用生产语料判断，避免把在用的译文误报失效。
    src_all = production_source_text()
    stale = []
    for k in zh:
        if not is_candidate(k):
            continue
        # found 是已解码实体/去掉行内标签后的界面原文（如 Save &amp; Re-patch → Save & Re-patch，
        # 可排序表头拼出的 sr-only 文本）；静态扫描已经看到的当然不算失效。
        if k in _RUNTIME_VERIFIED:
            continue
        if k not in found and k not in src_all:
            stale.append(k)

    report = {
        'missing_count': len(missing),
        'fragmented_count': len(fragmented),
        'stale_count': len(stale),
        'missing': missing,
        'fragmented': fragmented,
        'stale': stale[:200],
        'checked': len(found),
    }

    if args.json:
        print(json.dumps(report, ensure_ascii=False, indent=2))
    else:
        print('=== 汉化审计 ===')
        print('  扫描到静态文本 %d 条，翻译表 %d 条' % (len(found), len(zh)))
        print('  缺失 %d 条%s' % (len(missing), '' if not missing else '：'))
        for t in missing:
            print('    - %s  (来自 %s)' % (t, found[t]))
        if fragmented:
            print('  被标签切碎 %d 条（要按片段配词条，不能当整句）:' % len(fragmented))
            for t in fragmented:
                print('    ~ %s' % t)
        print('  失效 %d 条（生产源码与数据里都找不到，原文可能已改或界面已移除）' % len(stale))
        for t in stale[:30]:
            print('    ~ %s' % t)
        if len(stale) > 30:
            print('    … 还有 %d 条' % (len(stale) - 30))

    if missing:
        print('\n提示：缺失项直接加进 ops/i18n/zh.json，然后 bash ops/i18n/rebuild.sh')
        return 1
    if args.strict and stale:
        return 1
    return 0


if __name__ == '__main__':
    sys.exit(main())
