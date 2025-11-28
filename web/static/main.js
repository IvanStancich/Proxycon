/**
 * Proxycon Dashboard JavaScript Application
 * Vanilla JS implementation for the Proxycon Web UI Dashboard
 */

(function() {
    'use strict';

    // Dashboard Application Object
    var ProxyconDashboard = {
        // Application State
        state: {
            status: null,
            activity: [],
            stats: null,
            paused: false,
            eventSource: null,
            reconnectAttempts: 0,
            maxReconnectAttempts: 10,
            reconnectDelay: 1000
        },

        // Chart instances
        charts: {
            model: null,
            hourly: null
        },

        // DOM Element References
        elements: {},

        // API Methods
        api: {
            getStatus: function() {
                return fetch('/api/status')
                    .then(function(response) {
                        if (!response.ok) {
                            throw new Error('Failed to fetch status');
                        }
                        return response.json();
                    });
            },

            getActivity: function(limit) {
                var url = '/api/activity';
                if (limit) {
                    url += '?limit=' + limit;
                }
                return fetch(url)
                    .then(function(response) {
                        if (!response.ok) {
                            throw new Error('Failed to fetch activity');
                        }
                        return response.json();
                    });
            },

            getStats: function() {
                return fetch('/api/stats')
                    .then(function(response) {
                        if (!response.ok) {
                            throw new Error('Failed to fetch stats');
                        }
                        return response.json();
                    });
            },

            login: function() {
                return fetch('/api/login', { method: 'POST' })
                    .then(function(response) {
                        return response.json();
                    });
            },

            logout: function() {
                return fetch('/api/logout', { method: 'POST' })
                    .then(function(response) {
                        return response.json();
                    });
            },

            refresh: function() {
                return fetch('/api/refresh', { method: 'POST' })
                    .then(function(response) {
                        return response.json();
                    });
            }
        },

        // Initialize Dashboard
        init: function() {
            this.cacheElements();
            this.initCharts();
            this.bindEvents();
            this.loadInitialData();
            this.connectSSE();
        },

        // Cache DOM Elements
        cacheElements: function() {
            this.elements = {
                // Buttons
                btnLogin: document.getElementById('btn-login'),
                btnLogout: document.getElementById('btn-logout'),
                btnStop: document.getElementById('btn-stop'),
                btnRefresh: document.getElementById('btn-refresh'),
                btnPause: document.getElementById('btn-pause'),
                btnClear: document.getElementById('btn-clear'),

                // Auth Status
                authStatusBadge: document.getElementById('auth-status-badge'),
                authStatusText: document.getElementById('auth-status-text'),
                authExpiresText: document.getElementById('auth-expires-text'),

                // Proxy Status
                proxyStatusBadge: document.getElementById('proxy-status-badge'),
                proxyStatusText: document.getElementById('proxy-status-text'),
                proxyAddressText: document.getElementById('proxy-address-text'),
                proxyUptimeText: document.getElementById('proxy-uptime-text'),

                // Activity
                activitySection: document.querySelector('.activity-section'),
                activityTbody: document.getElementById('activity-tbody'),

                // Charts
                modelChart: document.getElementById('model-chart'),
                hourlyChart: document.getElementById('hourly-chart'),

                // Stats
                statTotal: document.getElementById('stat-total'),
                statSuccess: document.getElementById('stat-success'),
                statFailed: document.getElementById('stat-failed'),
                statLatency: document.getElementById('stat-latency'),

                // Footer
                connectionStatus: document.getElementById('connection-status')
            };
        },

        // Initialize Charts
        initCharts: function() {
            var self = this;

            // Model Distribution Pie Chart
            var modelCtx = this.elements.modelChart.getContext('2d');
            this.charts.model = new Chart(modelCtx, {
                type: 'doughnut',
                data: {
                    labels: [],
                    datasets: [{
                        data: [],
                        backgroundColor: [
                            '#4F46E5',
                            '#10B981',
                            '#F59E0B',
                            '#EF4444',
                            '#8B5CF6',
                            '#EC4899',
                            '#06B6D4',
                            '#84CC16'
                        ],
                        borderWidth: 0
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    plugins: {
                        legend: {
                            position: 'bottom',
                            labels: {
                                padding: 20,
                                usePointStyle: true,
                                pointStyle: 'circle'
                            }
                        }
                    },
                    cutout: '60%'
                }
            });

            // Requests per Hour Line Chart
            var hourlyCtx = this.elements.hourlyChart.getContext('2d');
            this.charts.hourly = new Chart(hourlyCtx, {
                type: 'line',
                data: {
                    labels: this.generateHourLabels(),
                    datasets: [{
                        label: 'Requests',
                        data: new Array(24).fill(0),
                        borderColor: '#4F46E5',
                        backgroundColor: 'rgba(79, 70, 229, 0.1)',
                        fill: true,
                        tension: 0.3,
                        pointRadius: 3,
                        pointHoverRadius: 5
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    plugins: {
                        legend: {
                            display: false
                        }
                    },
                    scales: {
                        x: {
                            grid: {
                                display: false
                            }
                        },
                        y: {
                            beginAtZero: true,
                            ticks: {
                                stepSize: 1
                            }
                        }
                    }
                }
            });
        },

        // Generate hour labels for the chart (past 24 hours)
        generateHourLabels: function() {
            var labels = [];
            var now = new Date();
            for (var i = 23; i >= 0; i--) {
                var hour = new Date(now.getTime() - i * 60 * 60 * 1000);
                labels.push(hour.getHours() + ':00');
            }
            return labels;
        },

        // Bind Event Listeners
        bindEvents: function() {
            var self = this;

            this.elements.btnLogin.addEventListener('click', function() {
                self.handleLogin();
            });

            this.elements.btnLogout.addEventListener('click', function() {
                self.handleLogout();
            });

            this.elements.btnRefresh.addEventListener('click', function() {
                self.handleRefresh();
            });

            this.elements.btnPause.addEventListener('click', function() {
                self.togglePause();
            });

            this.elements.btnClear.addEventListener('click', function() {
                self.clearActivity();
            });

            this.elements.btnStop.addEventListener('click', function() {
                self.handleStop();
            });
        },

        // Load Initial Data
        loadInitialData: function() {
            var self = this;

            // Load status
            this.api.getStatus()
                .then(function(data) {
                    self.state.status = data;
                    self.render.status(data);
                })
                .catch(function(error) {
                    console.error('Failed to load status:', error);
                });

            // Load activity
            this.api.getActivity(100)
                .then(function(data) {
                    self.state.activity = data.events || [];
                    self.render.activity(self.state.activity);
                })
                .catch(function(error) {
                    console.error('Failed to load activity:', error);
                });

            // Load stats
            this.api.getStats()
                .then(function(data) {
                    self.state.stats = data;
                    self.render.stats(data);
                    self.render.modelChart(data.by_model || {});
                    self.render.hourlyChart(data.by_hour || []);
                })
                .catch(function(error) {
                    console.error('Failed to load stats:', error);
                });
        },

        // Connect to SSE
        connectSSE: function() {
            var self = this;

            if (this.state.eventSource) {
                this.state.eventSource.close();
            }

            this.state.eventSource = new EventSource('/api/events');

            this.state.eventSource.onopen = function() {
                self.state.reconnectAttempts = 0;
                self.setConnectionStatus('connected');
            };

            this.state.eventSource.onerror = function(event) {
                self.setConnectionStatus('disconnected');
                self.state.eventSource.close();
                self.scheduleReconnect();
            };

            // Activity events
            this.state.eventSource.addEventListener('activity', function(event) {
                if (self.state.paused) return;

                try {
                    var data = JSON.parse(event.data);
                    self.addActivityEvent(data);
                } catch (e) {
                    console.error('Failed to parse activity event:', e);
                }
            });

            // Stats events
            this.state.eventSource.addEventListener('stats', function(event) {
                try {
                    var data = JSON.parse(event.data);
                    self.state.stats = data;
                    self.render.stats(data);
                    self.render.modelChart(data.by_model || {});
                    self.render.hourlyChart(data.by_hour || []);
                } catch (e) {
                    console.error('Failed to parse stats event:', e);
                }
            });

            // Status events
            this.state.eventSource.addEventListener('status', function(event) {
                try {
                    var data = JSON.parse(event.data);
                    self.state.status = data;
                    self.render.status(data);
                } catch (e) {
                    console.error('Failed to parse status event:', e);
                }
            });

            // Heartbeat
            this.state.eventSource.addEventListener('heartbeat', function(event) {
                // Just keep connection alive
            });
        },

        // Schedule Reconnection
        scheduleReconnect: function() {
            var self = this;

            if (this.state.reconnectAttempts >= this.state.maxReconnectAttempts) {
                console.error('Max reconnect attempts reached');
                return;
            }

            this.state.reconnectAttempts++;
            var delay = Math.min(
                this.state.reconnectDelay * Math.pow(2, this.state.reconnectAttempts - 1),
                30000
            );

            console.log('Reconnecting in ' + delay + 'ms (attempt ' + this.state.reconnectAttempts + ')');

            setTimeout(function() {
                self.connectSSE();
            }, delay);
        },

        // Set Connection Status
        setConnectionStatus: function(status) {
            var el = this.elements.connectionStatus;
            el.className = 'connection-status ' + status;

            switch (status) {
                case 'connected':
                    el.textContent = 'Connected';
                    break;
                case 'disconnected':
                    el.textContent = 'Disconnected';
                    break;
                default:
                    el.textContent = 'Connecting...';
            }
        },

        // Add Activity Event
        addActivityEvent: function(event) {
            // Add to beginning of array
            this.state.activity.unshift(event);

            // Limit to 100 items
            if (this.state.activity.length > 100) {
                this.state.activity.pop();
            }

            // Render single event
            this.render.addActivityRow(event, true);
        },

        // Render Methods
        render: {
            // Render Status Cards
            status: function(data) {
                var self = ProxyconDashboard;

                // Auth Status
                if (data.auth) {
                    var authStatus = data.auth.status || 'unknown';
                    self.elements.authStatusText.textContent = self.capitalize(authStatus);

                    // Set badge
                    var authBadgeClass = 'badge ';
                    switch (authStatus) {
                        case 'authenticated':
                            authBadgeClass += 'badge-success';
                            break;
                        case 'expired':
                            authBadgeClass += 'badge-error';
                            break;
                        default:
                            authBadgeClass += 'badge-warning';
                    }
                    self.elements.authStatusBadge.className = authBadgeClass;
                    self.elements.authStatusBadge.textContent = authStatus;

                    // Expiry
                    if (data.auth.expires_in_seconds !== undefined && data.auth.expires_in_seconds > 0) {
                        self.elements.authExpiresText.textContent = self.formatDuration(data.auth.expires_in_seconds);
                    } else {
                        self.elements.authExpiresText.textContent = '--';
                    }
                }

                // Proxy Status
                if (data.proxy) {
                    var proxyStatus = data.proxy.status || 'unknown';
                    self.elements.proxyStatusText.textContent = self.capitalize(proxyStatus);

                    // Set badge
                    var proxyBadgeClass = 'badge ';
                    switch (proxyStatus) {
                        case 'running':
                            proxyBadgeClass += 'badge-success';
                            break;
                        case 'stopped':
                            proxyBadgeClass += 'badge-error';
                            break;
                        default:
                            proxyBadgeClass += 'badge-warning';
                    }
                    self.elements.proxyStatusBadge.className = proxyBadgeClass;
                    self.elements.proxyStatusBadge.textContent = proxyStatus;

                    // Address
                    self.elements.proxyAddressText.textContent = data.proxy.address || '--';

                    // Uptime
                    if (data.proxy.uptime_seconds !== undefined && data.proxy.uptime_seconds > 0) {
                        self.elements.proxyUptimeText.textContent = self.formatDuration(data.proxy.uptime_seconds);
                    } else {
                        self.elements.proxyUptimeText.textContent = '--';
                    }
                }
            },

            // Render Activity Log
            activity: function(events) {
                var self = ProxyconDashboard;
                var tbody = self.elements.activityTbody;

                // Clear existing rows
                tbody.innerHTML = '';

                if (!events || events.length === 0) {
                    tbody.innerHTML = '<tr class="activity-row activity-row-empty"><td colspan="6" class="activity-empty">No activity yet</td></tr>';
                    return;
                }

                events.forEach(function(event) {
                    self.render.addActivityRow(event, false);
                });
            },

            // Add Single Activity Row
            addActivityRow: function(event, isNew) {
                var self = ProxyconDashboard;
                var tbody = self.elements.activityTbody;

                // Remove empty state row if exists
                var emptyRow = tbody.querySelector('.activity-row-empty');
                if (emptyRow) {
                    emptyRow.remove();
                }

                var tr = document.createElement('tr');
                tr.className = 'activity-row';

                // Determine row class based on status/type
                if (event.error) {
                    tr.classList.add('activity-row-error');
                } else if (event.status >= 400) {
                    tr.classList.add('activity-row-error');
                } else if (event.status >= 200 && event.status < 300) {
                    if (event.streaming) {
                        tr.classList.add('activity-row-streaming');
                    } else {
                        tr.classList.add('activity-row-success');
                    }
                } else if (event.type === 'request') {
                    tr.classList.add('activity-row-warning');
                }

                if (isNew) {
                    tr.classList.add('activity-row-new');
                }

                // Time
                var timeTd = document.createElement('td');
                timeTd.textContent = self.formatTime(event.timestamp);
                tr.appendChild(timeTd);

                // Method
                var methodTd = document.createElement('td');
                methodTd.textContent = event.method || '--';
                tr.appendChild(methodTd);

                // Path
                var pathTd = document.createElement('td');
                pathTd.className = 'text-ellipsis';
                pathTd.title = event.path || '';
                pathTd.textContent = event.path || '--';
                tr.appendChild(pathTd);

                // Model
                var modelTd = document.createElement('td');
                modelTd.className = 'text-ellipsis';
                modelTd.title = event.model || '';
                modelTd.textContent = self.formatModel(event.model) || '--';
                tr.appendChild(modelTd);

                // Status
                var statusTd = document.createElement('td');
                if (event.status) {
                    statusTd.textContent = event.status;
                    if (event.status >= 400) {
                        statusTd.className = 'status-code-error';
                    } else if (event.status >= 200 && event.status < 300) {
                        statusTd.className = 'status-code-success';
                    }
                } else if (event.error) {
                    statusTd.textContent = 'ERR';
                    statusTd.className = 'status-code-error';
                } else {
                    statusTd.textContent = '--';
                    statusTd.className = 'text-muted';
                }
                tr.appendChild(statusTd);

                // Latency
                var latencyTd = document.createElement('td');
                if (event.latency_ms !== undefined && event.latency_ms > 0) {
                    latencyTd.textContent = self.formatLatency(event.latency_ms);
                } else {
                    latencyTd.textContent = '--';
                    latencyTd.className = 'text-muted';
                }
                tr.appendChild(latencyTd);

                // Insert at beginning
                if (tbody.firstChild) {
                    tbody.insertBefore(tr, tbody.firstChild);
                } else {
                    tbody.appendChild(tr);
                }

                // Limit visible rows
                while (tbody.children.length > 100) {
                    tbody.removeChild(tbody.lastChild);
                }
            },

            // Render Stats Bar
            stats: function(data) {
                var self = ProxyconDashboard;

                if (data.summary) {
                    self.elements.statTotal.textContent = self.formatNumber(data.summary.total_requests || 0);
                    self.elements.statSuccess.textContent = self.formatNumber(data.summary.successful_requests || 0);
                    self.elements.statFailed.textContent = self.formatNumber(data.summary.failed_requests || 0);

                    if (data.summary.average_latency_ms !== undefined && data.summary.average_latency_ms > 0) {
                        self.elements.statLatency.textContent = self.formatLatency(data.summary.average_latency_ms);
                    } else {
                        self.elements.statLatency.textContent = '--';
                    }
                }
            },

            // Render Model Chart
            modelChart: function(byModel) {
                var self = ProxyconDashboard;
                var chart = self.charts.model;

                var labels = Object.keys(byModel);
                var data = labels.map(function(key) {
                    return byModel[key];
                });

                // Format labels for display
                labels = labels.map(function(label) {
                    return self.formatModel(label);
                });

                chart.data.labels = labels;
                chart.data.datasets[0].data = data;
                chart.update('none');
            },

            // Render Hourly Chart
            hourlyChart: function(byHour) {
                var self = ProxyconDashboard;
                var chart = self.charts.hourly;

                var data = new Array(24).fill(0);

                if (Array.isArray(byHour)) {
                    byHour.forEach(function(item) {
                        if (item.hour !== undefined && item.count !== undefined) {
                            // Map hour to correct position (current hour at the end)
                            var now = new Date();
                            var currentHour = now.getHours();
                            var offset = (item.hour - currentHour + 24) % 24;
                            var index = 23 - (23 - offset);
                            if (index >= 0 && index < 24) {
                                data[index] = item.count;
                            }
                        }
                    });
                }

                chart.data.labels = self.generateHourLabels();
                chart.data.datasets[0].data = data;
                chart.update('none');
            }
        },

        // UI Action Handlers
        handleLogin: function() {
            var self = this;
            this.elements.btnLogin.disabled = true;

            this.api.login()
                .then(function(response) {
                    if (response.success) {
                        console.log('Login initiated:', response.message);
                    } else {
                        alert('Login failed: ' + (response.message || 'Unknown error'));
                    }
                })
                .catch(function(error) {
                    console.error('Login error:', error);
                    alert('Login failed: ' + error.message);
                })
                .finally(function() {
                    self.elements.btnLogin.disabled = false;
                });
        },

        handleLogout: function() {
            var self = this;

            if (!confirm('Are you sure you want to logout?')) {
                return;
            }

            this.elements.btnLogout.disabled = true;

            this.api.logout()
                .then(function(response) {
                    if (response.success) {
                        console.log('Logged out successfully');
                        self.loadInitialData();
                    } else {
                        alert('Logout failed: ' + (response.message || 'Unknown error'));
                    }
                })
                .catch(function(error) {
                    console.error('Logout error:', error);
                    alert('Logout failed: ' + error.message);
                })
                .finally(function() {
                    self.elements.btnLogout.disabled = false;
                });
        },

        handleRefresh: function() {
            var self = this;
            this.elements.btnRefresh.disabled = true;

            this.api.refresh()
                .then(function(response) {
                    if (response.success) {
                        console.log('Token refreshed');
                        self.loadInitialData();
                    } else {
                        alert('Refresh failed: ' + (response.message || 'Unknown error'));
                    }
                })
                .catch(function(error) {
                    console.error('Refresh error:', error);
                    alert('Refresh failed: ' + error.message);
                })
                .finally(function() {
                    self.elements.btnRefresh.disabled = false;
                });
        },

        handleStop: function() {
            if (!confirm('Are you sure you want to stop the proxy server?')) {
                return;
            }
            // This would require a stop endpoint to be implemented
            alert('Stop functionality requires server-side implementation');
        },

        togglePause: function() {
            this.state.paused = !this.state.paused;

            if (this.state.paused) {
                this.elements.btnPause.textContent = 'Resume';
                this.elements.btnPause.classList.add('active');
                this.elements.activitySection.classList.add('paused');
            } else {
                this.elements.btnPause.textContent = 'Pause';
                this.elements.btnPause.classList.remove('active');
                this.elements.activitySection.classList.remove('paused');
            }
        },

        clearActivity: function() {
            this.state.activity = [];
            this.render.activity([]);
        },

        // Utility Methods
        formatTime: function(timestamp) {
            if (!timestamp) return '--';

            var date = new Date(timestamp);
            if (isNaN(date.getTime())) return '--';

            var hours = String(date.getHours()).padStart(2, '0');
            var minutes = String(date.getMinutes()).padStart(2, '0');
            var seconds = String(date.getSeconds()).padStart(2, '0');

            return hours + ':' + minutes + ':' + seconds;
        },

        formatDuration: function(seconds) {
            if (!seconds || seconds <= 0) return '--';

            var hours = Math.floor(seconds / 3600);
            var minutes = Math.floor((seconds % 3600) / 60);
            var secs = Math.floor(seconds % 60);

            if (hours > 0) {
                return hours + 'h ' + minutes + 'm';
            } else if (minutes > 0) {
                return minutes + 'm ' + secs + 's';
            } else {
                return secs + 's';
            }
        },

        formatLatency: function(ms) {
            if (ms === undefined || ms === null) return '--';

            if (ms < 1000) {
                return Math.round(ms) + 'ms';
            } else {
                return (ms / 1000).toFixed(1) + 's';
            }
        },

        formatNumber: function(num) {
            if (num === undefined || num === null) return '0';

            if (num >= 1000000) {
                return (num / 1000000).toFixed(1) + 'M';
            } else if (num >= 1000) {
                return (num / 1000).toFixed(1) + 'K';
            }
            return String(num);
        },

        formatModel: function(model) {
            if (!model) return null;

            // Shorten long model names for display
            var parts = model.split('-');
            if (parts.length >= 2) {
                // Return first part and version if available
                return parts[0] + '-' + parts[1];
            }
            return model;
        },

        capitalize: function(str) {
            if (!str) return '';
            return str.charAt(0).toUpperCase() + str.slice(1);
        }
    };

    // Initialize when DOM is ready
    document.addEventListener('DOMContentLoaded', function() {
        ProxyconDashboard.init();
    });

    // Expose for debugging
    window.ProxyconDashboard = ProxyconDashboard;
})();
