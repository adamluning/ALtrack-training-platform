// ===== Personal Bests =====
async function loadPersonalBests() {
    console.log("loadPersonalBests() called")

    let pbs = []
    if (isGuest) {
        pbs = await fetchPreviewData("pbs")
    } else {
        const res = await authFetch(`/api/pbs`)
        if (!res) return
        pbs = await res.json()
    }

    const container = document.getElementById("pb-list")
    container.innerHTML = ""
    const header = document.createElement("div")
    header.className = "pb-list-header"
    header.innerHTML = `
        <div class="pb-col pb-col-distance">Distance</div>
        <div class="pb-col pb-col-time">Time</div>
        <div class="pb-col pb-col-actions"></div>
    `
    container.appendChild(header)

    if (pbs) {
        pbs.forEach(pb => {
            const div = document.createElement("div")
            div.id = `pb-row-${pb.id}`
            div.innerHTML = renderPBCard(pb)
            container.appendChild(div)
        });
    }
}

function renderPBCard(pb) {
    const disabledAttr = isGuest ? "disabled" : ""
    const menuId = `pb-menu-${pb.id}`

    return `
    <div class="pb-card">
        <div class="pb-col pb-col-distance">${sportIcon(pb.sport || "running")} <b>${htmlEscape(pb.distance)}</b></div>
        <div class="pb-col pb-col-time">${pb.time}</div>
        <div class="pb-col pb-col-actions">
            <div class="row-menu">
                <button class="row-menu-trigger" onclick="toggleRowMenu(event, '${menuId}')" aria-label="PB options">${kebabIcon}</button>
                <div class="row-menu-dropdown" id="${menuId}">
                    <button ${disabledAttr} onclick="editPersonalBest(${pb.id})">${editIcon} Edit</button>
                    <button class="danger" ${disabledAttr} onclick="deletePersonalBest(${pb.id})">${trashIcon} Delete</button>
                </div>
            </div>
        </div>
    </div>
    `
}

function editPersonalBest(id) {
    closeAllRowMenus()
    if (isGuest) {
        setAppMessage("Preview mode is read-only.")
        return
    }

    const row = document.getElementById(`pb-row-${id}`)
    if (!row) return

    ;(async () => {
        const res = await authFetch("/api/pbs")
        if (!res?.ok) return
        const list = await res.json()
        const pb = list?.find(p => p.id === id)
        if (!pb) return

        row.innerHTML = `
        <div class="pb-edit-row">
            <div class="pb-edit-fields">
                <div class="session-edit-field">
                    <label>Distance or event</label>
                    <input id="edit-pb-distance-${id}" type="text" value="${htmlEscape(pb.distance)}">
                </div>
                <div class="session-edit-field">
                    <label>Time (hh:mm:ss)</label>
                    <input id="edit-pb-time-${id}" type="text" value="${htmlEscape(pb.time)}">
                </div>
                <div class="session-edit-field">
                    <label>Sport</label>
                    <select id="edit-pb-sport-${id}" class="sport-select">${sportOptions(pb.sport)}</select>
                </div>
            </div>
            <div class="pb-edit-actions">
                <button class="btn-secondary" onclick="cancelEditPersonalBest()">Cancel</button>
                <button class="btn-primary" onclick="savePersonalBestEdit(${id})">Save</button>
            </div>
        </div>
        `
    })()
}

function cancelEditPersonalBest() {
    loadPersonalBests()
}

async function savePersonalBestEdit(id) {
    const distance = document.getElementById(`edit-pb-distance-${id}`)?.value.trim() || ''
    const time = document.getElementById(`edit-pb-time-${id}`)?.value || ''
    const sport = document.getElementById(`edit-pb-sport-${id}`)?.value || "running"

    const res = await authFetch(`/api/pbs/${id}`, {
        method: 'PUT',
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify({ distance, time, sport })
    })
    if (!res?.ok) return

    loadPersonalBests()
}

async function addPersonalBest() {
    if (isGuest) {
        setAppMessage("Preview mode is read-only.")
        document.getElementById("pb-distance").value = ""
        document.getElementById("pb-time").value = ""
        return
    }

    const distance = document.getElementById("pb-distance").value.trim()
    let time = document.getElementById("pb-time").value
    const sport = document.getElementById("pb-sport").value

    const res = await authFetch("/api/pbs", {
        method: "POST",
        headers: {"Content-Type":"application/json"},
        body: JSON.stringify({
            distance,
            time: time,
            sport
        })
    })
    if (!res?.ok) return

    hideAddPBForm()
    loadPersonalBests()
}

async function deletePersonalBest(id) {
    closeAllRowMenus()
    if (isGuest) {
        setAppMessage("Preview mode is read-only.")
        return
    }

    await authFetch(`/api/pbs/${id}`, {
        method: "DELETE"
    })
    loadPersonalBests()
}
