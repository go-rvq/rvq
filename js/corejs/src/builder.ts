import type {EventFuncID, EventResponse, Location, PortalUpdate, Queries, QueryValue} from './types'
import {buildPushState, objectToFormData} from '@/utils'
import querystring from 'query-string'

declare let window: any

export interface PreFetchData {
  builder: Builder
  options: any
  url: string
}

// pendingLogin: the requests waiting for the login that is up (Builder.login),
// null when none is.
let pendingLogin: Array<() => void> | null = null

export class Builder {
  _eventFuncID: EventFuncID = { id: '__reload__' }
  _url?: string
  _method?: string
  _vars?: any
  _locals?: any
  _closer?: any
  _scope?: any = {}
  _loadPortalBody: boolean = false
  _form?: any = {}
  _formData?: any = {}
  _popstate?: boolean
  _pushState?: boolean
  _location?: Location
  // the address and the query of an event of no address of its own: of the
  // content it is in (base, go-plaid-event-base: a page drawn in a dialog)
  _baseURL?: string
  _baseQuery?: Record<string, QueryValue>
  // a reload in it (__reload__, of no address of its own): this event, its
  // query with it — the content drawn again, not the window
  _baseReload?: { event: string; query?: Record<string, QueryValue> }
  _updateRootTemplate?: any
  _buildPushStateResult?: any
  _parents?: any
  _preFetch: ((data: PreFetchData) => void)[] = []
  _noCache?: boolean = false
  _skipFiles?: boolean = false
  _postFetch: ((
      builder: Builder, data: Record<string, any>) => void)[] = []

  readonly ignoreErrors = [
    'Failed to fetch', // Chrome
    'NetworkError when attempting to fetch resource.', // Firefox
    'The Internet connection appears to be offline.', // Safari
    'Network request failed' // `cross-fetch`
  ]

  isIgnoreError = (err: any) => {
    if (err instanceof Error) {
      return this.ignoreErrors?.includes(err.message)
    }
    return false
  }

  runScript = (r: EventResponse) => {
    if (r.runScript) {
      let script = r.runScript
      if (this._scope) {
        script = 'with(this._scope) {\n' + script + '\n}'
      }
      new Function('vars', 'locals', 'form', 'closer', 'scope', 'plaid', script).apply(this, [
        this._vars,
        this._locals,
        this._form,
        this._closer,
        this._scope,
        (): Builder => {
          // of the content the event is of (base): its events, its reload
          return plaid()
            .vars(this._vars)
            .locals(this._locals)
            .form(this._form)
            .closer(this._closer)
            .updateRootTemplate(this._updateRootTemplate)
            .base(this._baseURL, this._baseQuery, this._baseReload)
        }
      ])
    }
    return r
  }

  // The session ended under a page that is still standing — a form half filled
  // in, a list the user was working through. The server said so with 401 and
  // loginURI (web.EventResponse.LoginURI), and nothing else in that response is
  // meant for us.
  //
  // So the page is left alone and a NEW request brings the login up. It carries
  // `vars` — enough for the login to show itself — and, in its scope, the way
  // back: onLoginSuccess. Whatever the login renders calls that once the session
  // is back, and THIS request runs again, so the click the user made goes
  // through as if nothing had happened.
  login = (r: EventResponse): EventResponse => {
    // one login at a time: the requests that find the session gone while it
    // is up (several widgets reloading, say) wait for it and run again once
    // it is back — never a login each
    const retry = () => {
      this.go()
    }
    if (pendingLogin) {
      pendingLogin.push(retry)
      return r
    }
    pendingLogin = [retry]
    if (window.__goplaid) {
      window.__goplaid.loginPending = true
    }
    plaid()
      .vars(this._vars)
      .updateRootTemplate(this._updateRootTemplate)
      .parseUrl(r.loginURI!)
      .scope({
        onLoginSuccess: () => {
          const waiting = pendingLogin || []
          pendingLogin = null
          if (window.__goplaid) {
            window.__goplaid.loginPending = false
          }
          waiting.forEach((f) => f())
        }
      })
      .go()
    return r
  }

  public parseUrl(url: string): Builder {
    const data = querystring.parseUrl(url, {
      arrayFormat: 'comma',
      parseFragmentIdentifier: true
    })

    this._url = data.url
    this._location = {}

    if (data.query.__execute_event__) {
      this.eventFunc(data.query.__execute_event__ as string)
      delete data.query.__execute_event__
    }

    Object.keys(data.query).forEach((key) => this.query(key, data.query[key] as QueryValue))

    return this
  }

  public eventFunc(id: string): Builder {
    this._eventFuncID.id = id
    return this
  }

  public updateRootTemplate(v: any): Builder {
    this._updateRootTemplate = v
    return this
  }

  public eventFuncID(v: EventFuncID): Builder {
    this._eventFuncID = v
    return this
  }

  public reload(): Builder {
    this._eventFuncID.id = '__reload__'
    return this
  }

  // if you call url(), it will post event func to this url, or else it will post to current window url
  public url(v: string): Builder {
    this._url = v
    return this
  }

  // base is the address and the query of the event when it has no address
  // of its own (url, location.url) — the content it is in, a page drawn in a
  // dialog of another (go-plaid-event-base) —; its query under the event's
  public base(
    url?: string,
    query?: Record<string, QueryValue>,
    reload?: { event: string; query?: Record<string, QueryValue> }
  ): Builder {
    this._baseURL = url || undefined
    this._baseQuery = query
    this._baseReload = reload?.event ? reload : undefined
    return this
  }

  // ownAddress says the event has an address of its own (url, location.url)
  private ownAddress(): boolean {
    return !!(this._url || this._location?.url)
  }

  public vars(v: any): Builder {
    this._vars = v
    return this
  }

  public closer(v: any): Builder {
    this._closer = v
    return this
  }

  public loadPortalBody(v: boolean): Builder {
    this._loadPortalBody = v
    return this
  }

  public locals(v: any): Builder {
    this._locals = v
    return this
  }

  public query(key: string, val: QueryValue): Builder {
    if (!this._location) {
      this._location = {}
    }
    if (!this._location.query) {
      this._location.query = {}
    }
    this._location.query[key] = val
    return this
  }

  public mergeQuery(v: boolean): Builder {
    if (!this._location) {
      this._location = {}
    }
    this._location.mergeQuery = v
    return this
  }

  public clearMergeQuery(clearKeys: string[]): Builder {
    if (!this._location) {
      this._location = {}
    }
    this._location.mergeQuery = true
    this._location.clearMergeQueryKeys = clearKeys
    return this
  }

  public location(v: Location): Builder {
    this._location = v
    return this
  }

  public stringQuery(v: string): Builder {
    if (!this._location) {
      this._location = {}
    }

    this._location.stringQuery = v
    return this
  }

  public pushState(v: boolean): Builder {
    this._pushState = v
    return this
  }

  public queries(v: Queries): Builder {
    if (!this._location) {
      this._location = {}
    }
    this._location.query = v
    return this
  }

  public pushStateURL(v: string): Builder {
    if (!this._location) {
      this._location = {}
    }
    this._location.url = v
    this.pushState(true)
    return this
  }

  public form(v: any): Builder {
    this._form = v
    return this
  }

  public scope(v: any): Builder {
    if (v) {
      this._scope = { ...(this._scope ?? {}), ...v }
    }
    return this
  }

  public formData(v: any): Builder {
    if (v) {
      this._formData = { ...(this._formData ?? {}), ...v }
    }
    return this
  }

  public skipFiles(v: boolean): Builder {
    this._skipFiles = v
    return this
  }

  public fieldValue(name: string, v: any): Builder {
    if (!this._form) {
      throw new Error('form not exist')
    }
    this._form[name] = v
    return this
  }

  public popstate(v: boolean): Builder {
    this._popstate = v
    return this
  }

  public preFetch(f: (d: PreFetchData) => void): Builder {
    this._preFetch.push(f)
    return this
  }

  public postFetch(f: (b: Builder, d: Record<string, any>) => void): Builder {
    this._postFetch.push(f)
    return this
  }

  public run(script: string): Builder {
    const f = new Function(script)
    f.apply(this)
    return this
  }

  public method(m: string): Builder {
    this._method = m
    return this
  }

  public parent(index: string, value: any): Builder {
    this._parents = this._parents || {}
    this._parents[index] = value
    return this
  }

  public noCache(): Builder {
    this._noCache = true
    return this
  }

  public buildFetchURL(): string {
    this.ensurePushStateResult()
    return this._buildPushStateResult.eventURL
  }

  public buildPushStateArgs(): [data: any, title: string, url?: string | null] {
    this.ensurePushStateResult()
    return this._buildPushStateResult.pushStateArgs
  }

  public onpopstate(event: any): Promise<void | EventResponse> {
    if (!event.state) {
      // hashtag changes will trigger popstate, when this happens, event.state is null.
      return Promise.reject('event state is undefined')
    }
    return this.popstate(true).location(event.state).reload().go()
  }

  public runPushState() {
    if (this._popstate !== true && this._pushState === true) {
      if (window.history.length <= 2) {
        window.history.pushState({ url: window.location.href }, '', window.location.href)
      }

      const args = this.buildPushStateArgs()

      if (args) {
        if (args[2]) {
          // remove eventID __reload__ because must return a JSON
          args[2] = args[2]?.replace(/__execute_event__=__reload__/, '')
              .replace(/\?&/, '?')
              .replace(/&&/, '&')
        }
        window.history.pushState(...args)
      }
    }
  }

  // baseReload: a reload in a content of its own (a page in a dialog: base)
  // is the content drawn again, its query the event's; nothing in the
  // window's history. Once: its event is no reload after it.
  private baseReload() {
    if (this._eventFuncID.id != '__reload__' || !this._baseReload || this.ownAddress()) {
      return
    }
    this._eventFuncID.id = this._baseReload.event
    // no query of its own: the address's kept (its reload's added)
    if (!this._location?.query) {
      this.mergeQuery(true)
    }
    Object.entries(this._baseReload.query || {}).forEach(([k, v]) => this.query(k, v))
    this._pushState = false
    this._method = 'POST'
    this._buildPushStateResult = null
  }

  public async fetch(): Promise<EventResponse> {
    this.baseReload()
    if (this._eventFuncID.id == '__reload__') {
      this._buildPushStateResult = null
    }

    const fetchOpts: RequestInit = {
      method: 'POST',
      redirect: 'follow',
      // says this is the page asking, not the browser navigating: a middleware
      // that finds the session gone answers 401 + loginURI instead of sending
      // the browser away — see web.PlaidRequestHeader
      headers: { ...requestHeadersOf(this._vars), 'X-Plaid-Request': '1' }
    }

    if (this._method) {
      fetchOpts.method = this._method
    }

    if (fetchOpts.method === 'POST') {
      const formData = new FormData()
      objectToFormData(this._form, formData)
      objectToFormData(this._formData, formData)

      if (this._skipFiles) {
        formData.forEach((value, key) => {
          // FormData entries are `string | File`; drop the non-string (file)
          // ones. (Avoids the narrowed `string instanceof Blob` type error.)
          if (typeof value !== 'string') {
            formData.delete(key);
          }
        })
        fetchOpts.body = new URLSearchParams([...formData.entries()] as string[][])
      } else {
        fetchOpts.body = formData
      }
    }

    window.dispatchEvent(new Event('fetchStart'))
    let fetchURL = this.buildFetchURL()

    if (this._preFetch.length) {
      const data = {
        builder: this,
        options: fetchOpts,
        url: fetchURL
      }
      this._preFetch.forEach((f) => {
        f(data)
      })
      fetchURL = data.url
    }

    let er: EventResponse = {}

    try {
      const r = await fetch(fetchURL, fetchOpts).catch((error) => {
        console.error(error)
        Promise.reject(error)
        // the server out of reach (restarting, the network down): said in
        // the page's message bar — never alert(), whose dialog stops the
        // page (and what reloads by itself, every few seconds, would raise
        // one after another)
        if (!this.isIgnoreError(error) && this._vars) {
          this._vars.presetsMessage = {
            show: true,
            message: 'O servidor não respondeu (' + error + '). Tente de novo em instantes.',
            color: 'error'
          }
        }
        // document.location.reload();
      })

      if (!r) {
        return er
      }

      if (!r.ok) {
        // 401 with a login URI is not an error to show: the session simply
        // ended. The body tells where the login is; goPre() takes it from
        // there and the page stays as it is.
        if (r.status === 401) {
          const unauthorized = await r.json().catch(() => null)
          if (unauthorized && unauthorized.loginURI) {
            return unauthorized
          }
        }

        this._vars.presetsMessage = {
          show: true,
          message: `Server Response Error: <code>${r.status}</code> (${r.statusText}). See window console for detail.`,
          color: 'error'
        }

        Promise.reject(new Error(`Response status: ${r.status} ${r.statusText}`))
        return er
      }

      if (r.redirected) {
        document.location.replace(r.url)
        return er
      }

      er = await r.json()
    } finally {
      window.dispatchEvent(new Event('fetchEnd'))
    }

    return er
  }

  public go(): Promise<EventResponse> {
    return this.goPre((b: Builder) => null)
  }

  public goPre(pre: (b: Builder) => void): Promise<EventResponse> {
    pre(this)

    this.baseReload()
    this.runPushState()

    return this.fetch()
      .then((r: EventResponse) => (r.loginURI ? this.login(r) : this.runScript(r)))
      .then((r: EventResponse) => {
        // nothing else in a login response is for us — see login()
        if (r.loginURI) {
          return r
        }

        if (r.pageTitle) {
          document.title = r.pageTitle
        }

        if (r.redirectURL) {
          // a page of the account N (/admin/u/N/…) goes on in it (the layout's
          // window.__rvqAccount, only there)
          const acc = (window as any).__rvqAccount
          document.location.replace(acc ? acc.fix(r.redirectURL) : r.redirectURL)
        }

        if (r.reloadPortals && r.reloadPortals.length > 0) {
          for (const portalName of r.reloadPortals) {
            const portal = window.__goplaid.portals[portalName]
            if (portal) {
              portal.reload()
            }
          }
        }

        // what goes after the push state (the flash): in the page it loads,
        // which replaces the one here — else lost with it
        const afterPushState = r.pushState ? (r.updatePortals || []).filter((pu) => pu.afterPushState) : []

        if (r.updatePortals && r.updatePortals.length > 0) {
          for (const pu of r.updatePortals) {
            if (afterPushState.includes(pu)) {
              continue
            }
            if (window.__goplaid.portals[pu.name]) {
              const { updatePortalTemplate } = window.__goplaid.portals[pu.name]
              if (updatePortalTemplate) {
                updatePortalTemplate(pu.body, pu.options)
              }
            } else if (pu.defer) {
              setTimeout(
                (pu: PortalUpdate) => {
                  if (window.__goplaid.portals[pu.name]) {
                    const { updatePortalTemplate } = window.__goplaid.portals[pu.name]
                    if (updatePortalTemplate) {
                      updatePortalTemplate(pu.body, pu.options)
                    }
                  } else {
                    console.error("go-plaid-portal defered '" + pu.name + "' does not exists.")
                  }
                },
                10,
                pu
              )
            } else {
              console.error("go-plaid-portal '" + pu.name + "' does not exists.")
            }
          }
        }

        if (r.pushState) {
          const before = afterPushState.map((pu) => window.__goplaid.portals[pu.name])
          return plaid()
            .updateRootTemplate(this._updateRootTemplate)
            .reload()
            .pushState(true)
            .location(r.pushState)
            .go()
            .then((r2: EventResponse) => {
              afterPushState.forEach((pu, i) => updatePortalOfNewPage(pu, before[i]))
              return r2
            })
        }

        this._postFetch.forEach((f) => f(this, r))

        if (this._loadPortalBody && r.body) {
          return r
        }

        if (r.body) {
          this._updateRootTemplate(r.body)
          return r
        }

        return r
      })
  }

  public json(): Promise<EventResponse> {
    return this.fetch().then((r: EventResponse) => {
      return r.data
    })
  }

  private ensurePushStateResult() {
    if (!this._noCache && this._buildPushStateResult) {
      return
    }

    const defaultURL = window.location.href

    let url = this._url
    if (!this.ownAddress() && (this._baseURL || this._baseQuery)) {
      // of no address of its own: the content's (base)
      url = this._baseURL
      if (this._baseQuery) {
        const loc: Location = this._location || (this._location = {})
        if (!loc.query) {
          // no query of its own: the address's kept, as of the window's
          loc.mergeQuery = true
        }
        loc.query = { ...this._baseQuery, ...(loc.query || {}) }
      }
    }

    if (url && this._parents) {
      const keys = Object.keys(this._parents)
      keys.forEach((k: any) => {
        url = (url as string).replace('{parent_' + k + '_id}', this._parents[k].toString())
      })
    }

    this._buildPushStateResult = buildPushState(
      {
        ...this._eventFuncID,
        ...{ location: this._location }
      },
      url || defaultURL
    )
  }
}

export function plaid(): Builder {
  return new Builder()
}

// requestHeadersOf are the headers the page asks every request to carry:
// vars.__requestHeaders, a name and its value — or a function that gives it,
// read at each request; an empty value is not sent.
export function requestHeadersOf(vars: any): Record<string, string> {
  const out: Record<string, string> = {}
  const hs = vars && vars.__requestHeaders
  if (!hs) {
    return out
  }
  for (const name of Object.keys(hs)) {
    let v = hs[name]
    if (typeof v === 'function') {
      try {
        v = v()
      } catch (e) {
        console.error(e)
        v = ''
      }
    }
    if (v !== undefined && v !== null && v !== '') {
      out[name] = String(v)
    }
  }
  return out
}

// updatePortalOfNewPage updates the portal of pu in the page just loaded:
// the one that is not old (the page before had it), once it is mounted —
// the old one at last, when the new page has none.
function updatePortalOfNewPage(pu: PortalUpdate, old: any, tries = 50) {
  const portal = window.__goplaid.portals[pu.name]
  if (portal && (portal !== old || tries <= 0)) {
    portal.updatePortalTemplate?.(pu.body, pu.options)
    return
  }
  if (tries > 0) {
    setTimeout(() => updatePortalOfNewPage(pu, old, tries - 1), 10)
  }
}
