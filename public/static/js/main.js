// mutex lock around chart initialization
let isInitializingChart1 = false;
let isInitializingChart2 = false;
let isInitializingChart3 = false;

// global htmx event handlers
document.addEventListener("DOMContentLoaded", (even) => {
  document.body.addEventListener("htmx:beforeSwap", function (evt) {
    if (
      evt.detail.xhr.status === 422 ||
      evt.detail.xhr.status === 401 ||
      evt.detail.xhr.status === 400
    ) {
      evt.detail.shouldSwap = true;
      evt.detail.isError = false;
    }
  });

  document.body.addEventListener("htmx:afterSwap", function (evt) {
    targetId = evt.detail.target.id;

    if (targetId == "chart1-data") {
      initChart1();
    } else if (targetId == "chart2-data") {
      initChart2();
    } else if (targetId == "chart3-data") {
      initChart3();
    } else {
      initAllCharts();
    }
  });

  initAllCharts();
});

function closeModal() {
  document.getElementById("modal-container").innerHTML = "";
  document.body.style.overflow = "auto";
}

function copyToClipboard(elementId) {
  const element = document.getElementById(elementId);
  element.select();
  document.execCommand("copy");

  const button = event.target;
  const originalText = button.textContent;
  button.textContent = "Copied!";
  setTimeout(() => {
    button.textContent = originalText;
  }, 2000);
}

document.addEventListener("htmx:afterRequest", function (evt) {
  if (
    event.detail.successful &&
    !event.detail.pathInfo.requestPath.includes("logout") &&
    !event.detail.pathInfo.requestPath === "/settings/create-api-key"
  ) {
    if (
      event.detail.requestConfig.verb === "post" ||
      event.detail.requestConfig.verb === "put" ||
      event.detail.requestConfig.verb === "delete"
    ) {
      closeModal();
    }
  }
});

document.addEventListener("keydown", function (evt) {
  if (evt.key === "Escape" || evt.key === "Ctrl+C") {
    const modalContainer = document.getElementById("modal-container");
    if (modalContainer && modalContainer.innerHTML.trim() !== "") {
      closeModal();
    }
  }
});

function toggleMenu(menuId) {
  const menu = document.getElementById(menuId);
  if (!menu) return;
  menu.classList.toggle("hidden");

  if (!menu.classList.contains("hidden")) {
    setTimeout(() => {
      document.addEventListener("click", function closeMenu(evt) {
        const button = document.getElementById(menuId + "-button");
        if (
          !menu.contains(evt.target) &&
          (!button || !button.contains(evt.target))
        ) {
          menu.classList.add("hidden");
          document.removeEventListener("click", closeMenu);
        }
      });
    });
  }
}

function initChart1() {
  if (isInitializingChart1) {
    return;
  }

  isInitializingChart1 = true;
  const chart1DataElement = document.getElementById("chart1-data");
  if (!chart1DataElement) {
    isInitializingChart1 = false;
    return;
  }

  const chart1Data = JSON.parse(chart1DataElement.textContent);

  const existingChart = Chart.getChart("chart1");
  if (existingChart) {
    existingChart.destroy();
  }

  setTimeout(() => {
    const chart1 = document.getElementById("chart1");

    if (chart1) {
      new Chart(chart1, {
        type: "doughnut",
        data: {
          labels: chart1Data.labels,
          datasets: [
            {
              data: chart1Data.data,
            },
          ],
        },
        options: {
          responsive: true,
          maintainAspectRatio: false,
          plugins: {
            legend: {
              display: false,
              labels: { color: "white" },
            },
          },
        },
      });
    }
    isInitializingChart1 = false;
  }, 50);
}

function initChart2() {
  if (isInitializingChart2) {
    return;
  }

  isInitializingChart2 = true;
  const chart2DataElement = document.getElementById("chart2-data");
  if (!chart2DataElement) {
    isInitializingChart2 = false;
    return;
  }

  const chart2Data = JSON.parse(chart2DataElement.textContent);

  const existingChart = Chart.getChart("chart2");
  if (existingChart) {
    existingChart.destroy();
  }

  setTimeout(() => {
    const chart2 = document.getElementById("chart2");

    if (chart2) {
      new Chart(chart2, {
        type: "bar",
        data: {
          labels: chart2Data.labels,
          datasets: [
            {
              data: chart2Data.data,
            },
          ],
        },
        options: {
          responsive: true,
          maintainAspectRatio: false,
          plugins: {
            legend: {
              display: false,
              labels: { color: "white" },
            },
          },
        },
      });
    }
    isInitializingChart2 = false;
  }, 50);
}

function initChart3() {
  if (isInitializingChart3) {
    return;
  }

  isInitializingChart3 = true;
  const chart3DataElement = document.getElementById("chart3-data");
  if (!chart3DataElement) {
    isInitializingChart3 = false;
    return;
  }

  const chart3Data = JSON.parse(chart3DataElement.textContent);

  const existingChart = Chart.getChart("chart3");
  if (existingChart) {
    existingChart.destroy();
  }

  setTimeout(() => {
    const chart3 = document.getElementById("chart3");

    if (chart3) {
      new Chart(chart3, {
        type: "line",
        data: {
          labels: chart3Data.labels,
          datasets: [
            {
              data: chart3Data.data,
            },
          ],
        },
        options: {
          responsive: true,
          maintainAspectRatio: false,
          plugins: {
            legend: {
              display: false,
              labels: { color: "white" },
            },
          },
        },
      });
    }
    isInitializingChart3 = false;
  }, 50);
}

function initAllCharts() {
  initChart1();
  initChart2();
  initChart3();
}
