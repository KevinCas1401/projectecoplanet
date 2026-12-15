lucide.createIcons();

function toggleSidebar() {
  document.getElementById("sidebar").classList.toggle("-translate-x-full");
  document.getElementById("overlay").classList.toggle("hidden");
}

function toggleMenu() {
  document.getElementById("userMenu").classList.toggle("hidden");
}

const monthNames = ["Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio", "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre"];
const dayNames = ["Dom", "Lun", "Mar", "Mié", "Jue", "Vie", "Sáb"];
const monthSelect = document.getElementById("monthSelect");
const calendarGrid = document.getElementById("calendarGrid");
const monthTitle = document.getElementById("monthTitle");

// Poblamos selector de meses
monthNames.forEach((month, i) => {
  const opt = document.createElement("option");
  opt.value = i;
  opt.textContent = month;
  monthSelect.appendChild(opt);
});

let today = new Date();
let currentMonth = today.getMonth();
let currentYear = today.getFullYear();
monthSelect.value = currentMonth;

// Función para renderizar calendario con días clickeables
function renderCalendar(month, year) {
  calendarGrid.innerHTML = "";
  monthTitle.textContent = `${monthNames[month]} ${year}`;

  // Encabezados de días
  dayNames.forEach(day => {
    const div = document.createElement("div");
    div.className = "day-header text-center font-semibold text-gray-600";
    div.textContent = day;
    calendarGrid.appendChild(div);
  });

  // Primer día del mes (0=Domingo,...)
  const firstDay = new Date(year, month, 1).getDay();
  // Días que tiene el mes
  const daysInMonth = new Date(year, month + 1, 0).getDate();

  // Celdas vacías para el primer día de la semana
  for (let i = 0; i < firstDay; i++) {
    const cell = document.createElement("div");
    cell.className = "day-cell";
    calendarGrid.appendChild(cell);
  }

  // Días con atributo data-date y clase para detectar clic
  for (let d = 1; d <= daysInMonth; d++) {
    const fechaCompleta = `${year}-${(month + 1).toString().padStart(2, '0')}-${d.toString().padStart(2, '0')}`;

    const cell = document.createElement("div");
    cell.className = "day-cell calendar-day p-2 border rounded cursor-pointer hover:bg-blue-100 text-center";
    cell.setAttribute("data-date", fechaCompleta);

    const num = document.createElement("div");
    num.className = "day-number text-sm font-medium";
    num.textContent = d;

    cell.appendChild(num);
    calendarGrid.appendChild(cell);
  }

  // Evento para abrir modal con fecha seleccionada
  const days = document.querySelectorAll(".calendar-day");
  days.forEach(day => {
    day.addEventListener("click", function () {
      const selectedDate = this.getAttribute("data-date");
      document.getElementById("fecha").value = selectedDate;
      document.getElementById("modal").classList.remove("hidden");

      // Opcional: limpiar formulario o mostrar campos condicionales según estado inicial
      document.getElementById("formulario").reset();
      document.getElementById("fecha").value = selectedDate;
      document.getElementById("camposCondicionales").classList.add("hidden");
    });
  });
}

// Cambiar mes al seleccionar en dropdown
monthSelect.addEventListener("change", () => {
  currentMonth = parseInt(monthSelect.value);
  renderCalendar(currentMonth, currentYear);
});

renderCalendar(currentMonth, currentYear);

// Cerrar modal con botones
document.getElementById("closeModal").addEventListener("click", () => {
  document.getElementById("modal").classList.add("hidden");
});

document.getElementById("cancelModal").addEventListener("click", () => {
  document.getElementById("modal").classList.add("hidden");
});

// Mostrar campos condicionales al elegir tipo compra o venta
document.getElementById("tipo").addEventListener("change", function () {
  const camposCondicionales = document.getElementById("camposCondicionales");
  if (this.value === "compra" || this.value === "venta") {
    camposCondicionales.classList.remove("hidden");
  } else {
    camposCondicionales.classList.add("hidden");
  }
});

// Manejo dinámico de sucursales y direcciones según empresa seleccionada
const sucursales = {
  "Empresa A": {
    "Sucursal A1": "Zona 1, Ciudad A",
    "Sucursal A2": "Zona 2, Ciudad A"
  },
  "Empresa B": {
    "Sucursal B1": "Zona 1, Ciudad B",
    "Sucursal B2": "Zona 2, Ciudad B"
  }
};

document.getElementById("empresa").addEventListener("change", function () {
  const empresa = this.value;
  const sucursalSelect = document.getElementById("sucursal");
  sucursalSelect.innerHTML = '<option value="">Seleccione una sucursal</option>';

  if (sucursales[empresa]) {
    Object.keys(sucursales[empresa]).forEach(sucursal => {
      const option = document.createElement("option");
      option.value = sucursal;
      option.textContent = sucursal;
      sucursalSelect.appendChild(option);
    });
  }

  // Limpiar dirección al cambiar empresa
  document.getElementById("direccion").value = "";
});

document.getElementById("sucursal").addEventListener("change", function () {
  const empresa = document.getElementById("empresa").value;
  const sucursal = this.value;
  const direccionInput = document.getElementById("direccion");

  direccionInput.value = sucursales[empresa]?.[sucursal] || "";
});
