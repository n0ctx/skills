/* Inline into the report; no dependencies. */
function scenario(p, up, down, weight) {
  if (![p,up,down,weight].every(Number.isFinite) || !(p>0 && up>p && down>=0 && down<p && weight>=0 && weight<=100)) return null;
  return { upside:100*(up/p-1), downside:100*(down/p-1), ratio:(up-p)/(p-down), breakeven:100*(p-down)/(up-down), portfolio:weight*(down/p-1) };
}
function bindScenario(root) {
  const form=root.querySelector('form'), output=root.querySelector('output');
  const update=()=>{const v=['price','up','down','weight'].map(k=>form.elements[k].valueAsNumber); const r=scenario(...v); output.textContent=r?`上行 ${r.upside.toFixed(1)}%｜下行 ${r.downside.toFixed(1)}%｜盈亏比 ${r.ratio.toFixed(2)}:1｜两情景盈亏平衡概率 ${r.breakeven.toFixed(1)}%｜组合压力损失 ${r.portfolio.toFixed(1)}%`:'请输入有效参数：0 ≤ 下行价 < 当前价 < 上行价，仓位 0–100%。';};
  form.addEventListener('input',update); form.addEventListener('reset',()=>queueMicrotask(update)); form.addEventListener('submit',e=>e.preventDefault()); update();
}
