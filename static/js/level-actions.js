const actionButtons = document.querySelectorAll('.level-management button[aria-controls]');

for (const button of actionButtons) {
    button.addEventListener('click', () => {
        const opening = button.getAttribute('aria-expanded') === 'false';
        for (const other of actionButtons) {
            const expanded = opening && other === button;
            document.getElementById(other.getAttribute('aria-controls')).hidden = !expanded;
            other.setAttribute('aria-expanded', String(expanded));
        }
    });
}
