// Sidebar Toggle Functionality
document.addEventListener('DOMContentLoaded', function() {
    const sidebarToggle = document.getElementById('sidebarToggle');
    const sidebar = document.querySelector('.sidebar');
    
    if (sidebarToggle && sidebar) {
        sidebarToggle.addEventListener('click', function() {
            sidebar.classList.toggle('collapsed');
        });
    }
    
    // Close sidebar when clicking outside on mobile
    document.addEventListener('click', function(event) {
        if (window.innerWidth <= 768) {
            if (!sidebar.contains(event.target) && !sidebarToggle.contains(event.target)) {
                sidebar.classList.add('collapsed');
            }
        }
    });
    
    // Handle window resize
    window.addEventListener('resize', function() {
        if (window.innerWidth > 768) {
            sidebar.classList.remove('collapsed');
        }
    });
});

// Accordion Toggle Function
function toggleAccordion(menuId) {
    const menu = document.getElementById(menuId);
    const arrow = menu.previousElementSibling.querySelector('.accordion-arrow');
    
    if (menu.style.display === 'none' || menu.style.display === '') {
        menu.style.display = 'block';
        arrow.style.transform = 'rotate(180deg)';
    } else {
        menu.style.display = 'none';
        arrow.style.transform = 'rotate(0deg)';
    }
}

// Auto-expand accordion based on current page
document.addEventListener('DOMContentLoaded', function() {
    const currentPath = window.location.pathname;
    
    // Check if current page is in employee submenu
    if (currentPath.includes('/employees') && !currentPath.includes('/employees/salary')) {
        const employeeMenu = document.getElementById('employee-menu');
        const employeeArrow = document.querySelector('#employee-menu').previousElementSibling.querySelector('.accordion-arrow');
        if (employeeMenu) {
            employeeMenu.style.display = 'block';
            employeeArrow.style.transform = 'rotate(180deg)';
        }
    }
    
    // Check if current page is in employee salary submenu
    if (currentPath.includes('/employees/salary')) {
        const employeeMenu = document.getElementById('employee-menu');
        const employeeArrow = document.querySelector('#employee-menu').previousElementSibling.querySelector('.accordion-arrow');
        if (employeeMenu) {
            employeeMenu.style.display = 'block';
            employeeArrow.style.transform = 'rotate(180deg)';
        }
    }
    
    // Check if current page is in transaction submenu
    if (currentPath.includes('/transactions')) {
        const transactionMenu = document.getElementById('transaction-menu');
        const transactionArrow = document.querySelector('#transaction-menu').previousElementSibling.querySelector('.accordion-arrow');
        if (transactionMenu) {
            transactionMenu.style.display = 'block';
            transactionArrow.style.transform = 'rotate(180deg)';
        }
    }
});
