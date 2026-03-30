let BOOKING_TTL_MINUTES = null;
let refreshingEvents = false;

const dateOptions = {
    day: '2-digit', month: 'long', year: 'numeric', hour: '2-digit', minute: '2-digit'
};

const getData = (json) => json.result || json;

async function initApp() {
    try {
        const res = await fetch('/config');
        if (res.ok) {
            const config = getData(await res.json());
            if (config.booking_ttl_minutes && config.booking_ttl_minutes > 0) {
                BOOKING_TTL_MINUTES = config.booking_ttl_minutes;
            }
        }
    } catch (e) {
        console.warn("error: can't load TTL param - timers will be disabled.");
    }
    loadEvents();
}

async function renderEventCard(eventId) {
    try {
        const detailRes = await fetch(`/events/${eventId}`);
        if (!detailRes.ok) return;

        const details = getData(await detailRes.json());
        const now = Date.now();

        const activeBookings = (details.bookings || []).filter(b => {
            if (b.confirmed || b.Confirmed) return true;
            if (!BOOKING_TTL_MINUTES) return true;
            const createdAt = new Date(b.created_at || b.CreatedAt).getTime();
            return (createdAt + (BOOKING_TTL_MINUTES * 60 * 1000)) > now;
        });

        const formattedDate = new Date(details.event_date).toLocaleString('ru-RU', dateOptions);
        let card = document.getElementById(`event-card-${eventId}`);

        if (!card) {
            card = document.createElement('div');
            card.id = `event-card-${eventId}`;
            card.className = 'event-card';
            document.getElementById('events-container').appendChild(card);
        }

        let bookingsHtml = '';
        if (activeBookings.length > 0) {
            activeBookings.forEach(b => {
                const bId = b.id || b.ID;
                const isConfirmed = b.confirmed || b.Confirmed;
                const createdAt = new Date(b.created_at || b.CreatedAt).getTime();

                let statusContent = '';
                if (isConfirmed) {
                    statusContent = '<span class="status-ok">Оплачено</span>';
                } else if (BOOKING_TTL_MINUTES) {
                    statusContent = `
                        <span class="status-wait">Истечет: 
                            <span class="timer" data-start="${createdAt}">--:--</span>
                        </span>
                        <button class="confirm-btn" onclick="confirmBooking(${eventId}, ${bId})">Оплатить</button>`;
                } else {
                    statusContent = `
                        <span class="status-wait">Ожидает оплаты</span>
                        <button class="confirm-btn" onclick="confirmBooking(${eventId}, ${bId})">Оплатить</button>`;
                }

                bookingsHtml += `
                    <li class="booking-item" id="booking-${bId}" data-event-id="${eventId}">
                        <span>Бронь #${bId}</span>
                        <div>${statusContent}</div>
                    </li>`;
            });
        } else {
            bookingsHtml = '<li class="booking-item no-bookings">Бронирований нет</li>';
        }

        card.innerHTML = `
            <div class="event-header">
                <h2>${details.name}</h2>
                <span class="event-date">${formattedDate}</span>
            </div>
            <p>Доступно мест: <strong>${details.available_tickets} / ${details.total_tickets}</strong></p>
            <button onclick="bookPlace(${eventId})">Забронировать</button>
            <ul class="booking-list">${bookingsHtml}</ul>
        `;
    } catch (e) {
        console.error(e);
    }
}

setInterval(() => {
    if (!BOOKING_TTL_MINUTES) return;

    const now = Date.now();
    document.querySelectorAll('.timer').forEach(timerSpan => {
        const li = timerSpan.closest('.booking-item');
        if (li.hasAttribute('data-expired')) return;

        const startTimestamp = parseInt(timerSpan.getAttribute('data-start'));
        const expiresAt = startTimestamp + (BOOKING_TTL_MINUTES * 60 * 1000);
        const diff = expiresAt - now;

        if (diff <= 0) {
            li.setAttribute('data-expired', 'true');
            li.style.opacity = '0.3';
            timerSpan.innerText = "0:00";
            const eventId = li.getAttribute('data-event-id');
            setTimeout(() => renderEventCard(eventId), 3000);
        } else {
            const mins = Math.floor(diff / 60000);
            const secs = Math.floor((diff % 60000) / 1000);
            timerSpan.innerText = `${mins}:${secs < 10 ? '0' : ''}${secs}`;
        }
    });
}, 1000);

async function loadEvents() {
    if (refreshingEvents) return;
    refreshingEvents = true;
    const container = document.getElementById('events-container');
    try {
        const res = await fetch('/events');
        const events = getData(await res.json());
        if (!Array.isArray(events) || events.length === 0) {
            container.innerHTML = '<p style="text-align:center">Мероприятий пока нет.</p>';
        } else {
            container.innerHTML = '';
            for (const e of events) {
                await renderEventCard(e.id || e.ID);
            }
        }
    } finally { refreshingEvents = false; }
}

async function bookPlace(eventId) {
    const res = await fetch(`/events/${eventId}/book`, { method: 'POST' });
    if (res.ok) await renderEventCard(eventId);
    else alert((await res.json()).error);
}

async function confirmBooking(eventId, bookingId) {
    const res = await fetch(`/events/${eventId}/confirm`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ booking_id: bookingId })
    });
    if (res.ok) await renderEventCard(eventId);
}

async function submitNewEvent() {
    const name = document.getElementById('name').value;
    const date = document.getElementById('date').value;
    const tickets = document.getElementById('tickets').value;
    if (!name || !date || !tickets) return alert("Заполните все поля");

    const res = await fetch('/events', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
            name,
            event_date: new Date(date).toISOString(),
            total_tickets: parseInt(tickets)
        })
    });
    if (res.ok) window.location.href = '/';
    else alert((await res.json()).error);
}

document.addEventListener('DOMContentLoaded', initApp);