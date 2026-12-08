// Sample recaps shared by all three poster styles. Busy day is trimmed from tmp/yesterday.md.
// Item kinds: pr {no, st, t, add, del} · rel {tag} · commit {sha, t, add, del} · review {no, st, t, by} · issue {no, st, t}
(function () {
  window.DAYS = {
    normal: {
      user: 'yuler', date: '2026-12-07', tz: 'Asia/Shanghai', cmd: 'gh recap --yesterday --poster',
      sum: { repos: 3, prs: 3, merged: 2, reviews: 1, prc: 7, dc: 2, issues: 1, rel: 1, add: 2052, del: 634 },
      repos: [
        {
          name: 'yuler/airvoice', items: [
            { k: 'pr', no: 88, st: 'MERGED', t: '✨ [android] Match iOS sheet chrome and auto-focus keyboard on Home return', add: 844, del: 128 },
            { k: 'pr', no: 87, st: 'MERGED', t: '✨ [desktop,mobile] Add remote voice target indicators and mobile quick toggle', add: 580, del: 69 },
            { k: 'rel', tag: 'v0.6.22' },
            { k: 'review', no: 90, st: 'APPROVED', t: '🐛 [ios] Keep dictation alive across scene phase changes', by: 'octocat' },
          ],
        },
        {
          name: 'yuler/gh-recap', items: [
            { k: 'pr', no: 12, st: 'OPEN', t: '✨ [poster] Add code, receipt and terminal poster styles', add: 612, del: 430 },
            { k: 'commit', sha: 'a1b2c3d', t: '📝 [readme] Document --poster-style', add: 12, del: 3 },
            { k: 'issue', no: 11, st: 'OPEN', t: '🐛 [poster] Long PR titles clip at the right edge' },
          ],
        },
        {
          name: 'yuler/dotfiles', priv: true, items: [
            { k: 'commit', sha: 'f1a7a77', t: '✨ [omarchy] Bind Airvoice trigger to Ctrl+Shift+A', add: 4, del: 4 },
          ],
        },
      ],
      moreRepos: 0,
    },
    busy: {
      user: 'yuler', date: '2026-12-07', tz: 'Asia/Shanghai', cmd: 'gh recap --yesterday --poster',
      sum: { repos: 13, prs: 23, merged: 21, reviews: 0, prc: 61, dc: 43, issues: 2, rel: 14, add: 28431, del: 5642 },
      repos: [
        {
          name: 'yuler/airvoice', more: 15, summary: '11 PRs · 1 issue · 7 releases', items: [
            { k: 'pr', no: 88, st: 'MERGED', t: '✨ [android] Match iOS sheet chrome and auto-focus keyboard on Home return', add: 844, del: 128 },
            { k: 'pr', no: 87, st: 'MERGED', t: '✨ [desktop,mobile] Add remote voice target indicators and mobile quick toggle', add: 580, del: 69 },
            { k: 'pr', no: 85, st: 'MERGED', t: '✨ [desktop] Add key-listening voice hotkey recorder and Wayland trigger tip', add: 992, del: 76 },
            { k: 'rel', tag: 'v0.6.22' },
          ],
        },
        {
          name: 'yuler/dustlight', priv: true, more: 4, summary: '2 PRs · 1 issue · 5 releases', items: [
            { k: 'pr', no: 98, st: 'MERGED', t: '✨ [ios] Adaptive five-posture layouts, local Dust Rank, and PR screenshots', add: 6185, del: 1704 },
            { k: 'pr', no: 105, st: 'MERGED', t: '⚡ [ci] Share DerivedData and support xcodebuild job cap', add: 22, del: 10 },
            { k: 'issue', no: 104, st: 'CLOSED', t: '⚡ [ci] Optimize macmini-dustlight self-hosted runner build & test speed' },
            { k: 'rel', tag: 'v0.0.63' },
          ],
        },
        {
          name: 'yuler/ear', more: 2, summary: '4 PRs · 2 releases', items: [
            { k: 'pr', no: 72, st: 'MERGED', t: '✨ [web] Redesign landing page with Sonic Ember theme, custom icons, and visual-first layout', add: 3154, del: 812 },
            { k: 'pr', no: 71, st: 'CLOSED', t: '✨ [web] Redesign landing page in Bento style with Ear Mirror', add: 2597, del: 2614 },
            { k: 'pr', no: 73, st: 'MERGED', t: '🐛 [ios] Fix infinite SwiftUI render loop in PlayerPiPController on video open', add: 120, del: 28 },
            { k: 'pr', no: 74, st: 'MERGED', t: '🐛 [web] Split GitHub Pages upload and deploy into separate jobs', add: 14, del: 9 },
          ],
        },
        {
          name: 'yuler/dotfiles', more: 2, summary: '6 commits', items: [
            { k: 'commit', sha: 'f1a7a77', t: '✨ [omarchy] Bind Airvoice trigger to Ctrl+Shift+A', add: 4, del: 4 },
            { k: 'commit', sha: '83f8ed1', t: '🐛 [bin] Send herdr toasts as transient notifications', add: 18, del: 6 },
            { k: 'commit', sha: '1fc0193', t: '🔧 [grok] Use default model selector', add: 1, del: 1 },
            { k: 'commit', sha: 'e1a1259', t: '🐛 [agents] Avoid optional git locks in agy statusline', add: 9, del: 3 },
          ],
        },
      ],
      moreRepos: 9,
    },
    empty: {
      user: 'yuler', date: '2026-12-06', tz: 'Asia/Shanghai', cmd: 'gh recap --date 2026-12-06 --poster',
      sum: { repos: 0, prs: 0, merged: 0, reviews: 0, prc: 0, dc: 0, issues: 0, rel: 0, add: 0, del: 0 },
      repos: [],
      moreRepos: 0,
    },
  }

  // Shared helpers for the renderers in screens.js.
  const n = v => v.toLocaleString('en-US')
  const k = v => (v >= 10000 ? (v / 1000).toFixed(1) + 'k' : n(v))
  const esc = s => String(s).replace(/[&<>"]/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c])
  const cut = (s, max) => (Array.from(s).length > max ? Array.from(s).slice(0, max - 1).join('') + '…' : s)
  const plural = (v, one, many) => `${v} ${v === 1 ? one : many}`
  const repoSummary = r => {
    if (r.summary) return r.summary
    const c = { pr: 0, commit: 0, review: 0, issue: 0, rel: 0 }
    r.items.forEach(i => c[i.k]++)
    return [
      c.pr && plural(c.pr, 'PR', 'PRs'), c.commit && plural(c.commit, 'commit', 'commits'),
      c.review && plural(c.review, 'review', 'reviews'), c.issue && plural(c.issue, 'issue', 'issues'),
      c.rel && plural(c.rel, 'release', 'releases'),
    ].filter(Boolean).join(' · ')
  }
  window.RECAP = { n, k, esc, cut, plural, repoSummary }
})()
