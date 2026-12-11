#!/usr/bin/env bash
# 画布设计审计总入口。
#
# 这 8 项每一项都对应一次真实翻车，不是凭空想的检查项：
#
#   ① 结构       <button> 嵌 <button> 导致 DOM 崩坏；图标按钮 padding 污染；
#                width:100% + margin 溢出；缺 <x-dc> 包裹导致画布报错
#   ② 几何       越界、可点元素重叠、文字裁切、容器内容溢出、零尺寸、行内错位
#   ③ 一致性     同一语义在不同板长不一样（按钮 19 种尺寸、胶囊 5 种高度）
#   ④ 规格       状态词写中文、类型码不在规格清单、四类点顺序错
#   ⑤ 样式缺口   class 用了但样式被误删（.cat 消失后行高 121px）
#   ⑥ 列定义     表头列与规格写的列序不一致（多列/少列/换序）
#   ⑦ 标注隔离   标注、规格编号被塞进界面（反复犯）
#   ⑧ 空白       主内容区大面积死白
#
# 用法:
#   tools/canvas-audit/run.sh            # 全跑，任何一项红就 exit 1
#   tools/canvas-audit/run.sh --quick    # 跳过需要浏览器的（②③⑧）
#
# 依赖: python3, node, playwright（用 NODE_PATH 指向已装的副本）

set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$HERE/../.." && pwd)"
PROJ="$REPO/artifacts/iecscope-mvp-桌面界面/project"

QUICK=0
[ "${1:-}" = "--quick" ] && QUICK=1

# 风格 A 的主界面板集合（改了名字要同步这里）
BOARDS="Overview-A.dc.html OverviewEdit-A.dc.html Workspace-A.dc.html Objects-A.dc.html
Telegrams-A.dc.html Telegrams-Narrow-A.dc.html Files-A.dc.html InstanceSettings-A.dc.html SidebarMenus-A.dc.html"
APP="Instances-A.dc.html Wizard1-A.dc.html Wizard2-A.dc.html Wizard3-A.dc.html Wizard2-101-A.dc.html Workspace101-A.dc.html
Settings-A.dc.html SettingsAppearance-A.dc.html SettingsData-A.dc.html
SettingsRecords-A.dc.html SettingsAgent-A.dc.html Assets-A.dc.html
DatasetEditor-A.dc.html Detail-A.dc.html"

fail=0
run() {
  local name="$1"; shift
  printf '%-14s' "$name"
  if out=$("$@" 2>&1); then
    echo "OK"
    [ -n "${VERBOSE:-}" ] && echo "$out" | sed 's/^/               /'
  else
    echo "FAIL"
    echo "$out" | sed 's/^/               /'
    fail=1
  fi
}

# playwright 可能装在 npx 缓存里
if [ -z "${NODE_PATH:-}" ]; then
  for d in "$HOME"/.npm/_npx/*/node_modules; do
    if [ -d "$d/playwright" ]; then export NODE_PATH="$d"; break; fi
  done
fi

cd "$PROJ" || exit 1

echo "画布审计 · $(basename "$PROJ")"
echo

run "① 结构"   python3 "$HERE/structure_audit.py" $BOARDS $APP

if [ "$QUICK" = "0" ] && [ -n "${NODE_PATH:-}" ]; then
  run "② 几何"   node "$HERE/audit_all.mjs" $BOARDS $APP
  run "③ 一致性" node "$HERE/consistency_audit.mjs" --assert
  run "⑧ 空白"   node "$HERE/blank_audit.mjs"  $BOARDS $APP
  run "⑨ 装得下" node "$HERE/fit_audit.mjs"    "${PROJ:?}"
else
  echo "② 几何        SKIP（无 playwright 或 --quick）"
  echo "③ 一致性      SKIP"
  echo "⑧ 空白        SKIP"
fi

run "④ 规格"   python3 "$HERE/spec_audit.py"
run "⑤ 样式缺口" python3 "$HERE/style_gap_audit.py"
run "⑥ 列定义" python3 "$HERE/column_audit.py"
run "⑦ 标注隔离" python3 "$HERE/annotation_audit.py"
run "⑩ 控件形态" python3 "$HERE/control_audit.py" $BOARDS $APP
run "⑪ 类型块连续" python3 "$HERE/block_audit.py" $BOARDS $APP
run "⑫ 接线"      python3 "$HERE/wiring_audit.py"

echo
if [ "$fail" = "0" ]; then
  echo "全部通过"
else
  echo "有检查失败——不许交付"
  exit 1
fi
